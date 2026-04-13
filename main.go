package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fogleman/nes/nes"
	"github.com/fogleman/nes/ui"
	"github.com/gorilla/websocket"
)

var (
	headless = flag.Bool("headless", false, "run in headless mode (no GUI)")
	maxFPS   = flag.Bool("max-fps", false, "max frame rate mode (no speed limit, for training)")
	port     = flag.Int("port", 8080, "HTTP server port")
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	flag.Parse()

	paths := getPaths()
	if len(paths) == 0 {
		log.Fatalln("no rom files specified or found")
	}
	romPath := paths[0]

	console, err := nes.NewConsole(romPath)
	if err != nil {
		log.Fatalf("Failed to create console: %v\n", err)
	}

	// 跳过 APU（避免 sampleRate=0 除零，且不需要音频）
	console.Headless = true

	var mu sync.Mutex

	// 非训练模式：游戏自动跑 60fps（给人玩/WebSocket 用）
	// --max-fps 训练模式：不自动跑，由 /step 接口驱动
	if !*maxFPS {
		go func() {
			frameDuration := time.Second / 60
			for {
				start := time.Now()
				mu.Lock()
				console.StepFrame()
				mu.Unlock()
				if d := frameDuration - time.Since(start); d > 0 {
					time.Sleep(d)
				}
			}
		}()
	}

	mux := http.NewServeMux()

	// GET /gamepad — HTML 虚拟手柄页面
	mux.HandleFunc("/gamepad", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(gamepadHTML))
	})

	// GET /input — WebSocket 手柄输入
	mux.HandleFunc("/input", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("[ws] upgrade error: %v\n", err)
			return
		}
		defer conn.Close()
		log.Println("[ws] connected")

		conn.WriteJSON(map[string]string{
			"status":  "connected",
			"buttons": "[A, B, Select, Start, Up, Down, Left, Right]",
		})

		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				break
			}

			// 支持两种格式:
			//   [0,0,0,1,0,0,0,0]               单次按键
			//   [[0,0,0,1,0,0,0,0],[0,0,0,0,0,0,0,0]]  批量(每条间隔33ms)
			message = bytes.TrimSpace(message)
			if len(message) < 2 {
				continue
			}

			// 判断是 [[...]] 还是 [...]
			// [[... 开头 = 批量
			if message[0] == '[' && message[1] == '[' {
				var msgs [][8]int
				if err := json.Unmarshal(message, &msgs); err != nil {
					continue
				}
				for _, buttons := range msgs {
					mu.Lock()
					console.SetButtons1(intsToBools(buttons))
					mu.Unlock()
					time.Sleep(33 * time.Millisecond)
				}
			} else {
				var buttons [8]int
				if err := json.Unmarshal(message, &buttons); err != nil {
					continue
				}
				mu.Lock()
				console.SetButtons1(intsToBools(buttons))
				mu.Unlock()
			}
		}
		log.Println("[ws] disconnected")
	})

	// GET /screenshot — PNG 截图
	// 可选参数: ?x=36&y=197&w=56&h=12 截取部分区域
	mux.HandleFunc("/screenshot", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		buf := console.Buffer()
		mu.Unlock()

		q := r.URL.Query()
		xs, ys, ws, hs := q.Get("x"), q.Get("y"), q.Get("w"), q.Get("h")

		if xs != "" && ys != "" && ws != "" && hs != "" {
			x0, _ := strconv.Atoi(xs)
			y0, _ := strconv.Atoi(ys)
			cw, _ := strconv.Atoi(ws)
			ch, _ := strconv.Atoi(hs)
			// 边界检查
			if x0 < 0 { x0 = 0 }
			if y0 < 0 { y0 = 0 }
			if x0+cw > 256 { cw = 256 - x0 }
			if y0+ch > 240 { ch = 240 - y0 }
			sub := buf.SubImage(image.Rect(x0, y0, x0+cw, y0+ch))
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Access-Control-Allow-Origin", "*")
			png.Encode(w, sub)
		} else {
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Access-Control-Allow-Origin", "*")
			png.Encode(w, buf)
		}
	})

	// POST /reset — 重置游戏
	mux.HandleFunc("/reset", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		console.Reset()
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		log.Println("[reset]")
	})

	// POST /step — AI 训练用：设按键 + 推 N 帧 + 返回 256x240 灰度 raw bytes
	// Body: {"buttons": [0,0,0,0,1,0,0,0], "n": 30}
	// Response: 61440 bytes raw grayscale 256x240 (application/octet-stream)
	mux.HandleFunc("/step", func(w http.ResponseWriter, r *http.Request) {
		var req StepRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.N < 30 {
			req.N = 30
		}
		mu.Lock()
		console.SetButtons1(intsToBools(req.Buttons))
		for i := 0; i < req.N; i++ {
			console.StepFrame()
		}
		buf := console.Buffer()
		gray := fullGray(buf)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Write(gray)
	})

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("ROM: %s | headless=%v max-fps=%v\n", romPath, *headless, *maxFPS)
	log.Printf("  http://localhost%s/gamepad    — HTML 虚拟手柄\n", addr)
	log.Printf("  ws://localhost%s/input        — WebSocket 手柄输入\n", addr)
	log.Printf("  http://localhost%s/screenshot — PNG 截图\n", addr)
	log.Printf("  http://localhost%s/reset      — 重置游戏\n", addr)
	log.Printf("  http://localhost%s/step       — AI训练: POST {\"buttons\":[0,0,0,0,0,0,0,0],\"n\":4} → 84x84 灰度\n", addr)

	if *headless {
		log.Fatal(http.ListenAndServe(addr, mux))
	} else {
		go func() {
			log.Fatal(http.ListenAndServe(addr, mux))
		}()
		ui.RunSpectator(romPath, console)
	}
}

// ---------------------------------------------------------------------------
// Types
// ---------------------------------------------------------------------------

// intsToBools 把 [8]int 转成 [8]bool
func intsToBools(in [8]int) [8]bool {
	var out [8]bool
	for i, v := range in {
		out[i] = v != 0
	}
	return out
}

type StepRequest struct {
	Buttons [8]int `json:"buttons"` // [A, B, Select, Start, Up, Down, Left, Right] 1=按下 0=松开
	N       int    `json:"n"`       // 推进帧数
}

// fullGray 将 256x240 RGBA 转为 256x240 灰度 raw bytes (61440 bytes)
func fullGray(buf *image.RGBA) []byte {
	result := make([]byte, 256*240)
	for y := 0; y < 240; y++ {
		for x := 0; x < 256; x++ {
			c := buf.RGBAAt(x, y)
			result[y*256+x] = uint8(0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B))
		}
	}
	return result
}


// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func getPaths() []string {
	args := flag.Args()
	if len(args) > 0 {
		return []string{args[0]}
	}
	arg, _ := os.Getwd()
	info, err := os.Stat(arg)
	if err != nil {
		return nil
	}
	if info.IsDir() {
		infos, err := ioutil.ReadDir(arg)
		if err != nil {
			return nil
		}
		var result []string
		for _, info := range infos {
			name := info.Name()
			if !strings.HasSuffix(name, ".nes") {
				continue
			}
			result = append(result, path.Join(arg, name))
		}
		return result
	}
	return []string{arg}
}
