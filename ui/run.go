package ui

import (
	"log"
	"runtime"

	"github.com/fogleman/nes/nes"
	"github.com/go-gl/gl/v2.1/gl"
	"github.com/go-gl/glfw/v3.2/glfw"
	"github.com/gordonklaus/portaudio"
)

const (
	width  = 256
	height = 240
	scale  = 3
	title  = "NES"
)

func init() {
	// we need a parallel OS thread to avoid audio stuttering
	runtime.GOMAXPROCS(2)

	// we need to keep OpenGL calls on a single thread
	runtime.LockOSThread()
}

func Run(paths []string) {
	// initialize audio
	portaudio.Initialize()
	defer portaudio.Terminate()

	audio := NewAudio()
	if err := audio.Start(); err != nil {
		log.Fatalln(err)
	}
	defer audio.Stop()

	// initialize glfw
	if err := glfw.Init(); err != nil {
		log.Fatalln(err)
	}
	defer glfw.Terminate()

	// create window
	glfw.WindowHint(glfw.ContextVersionMajor, 2)
	glfw.WindowHint(glfw.ContextVersionMinor, 1)
	window, err := glfw.CreateWindow(width*scale, height*scale, title, nil, nil)
	if err != nil {
		log.Fatalln(err)
	}
	window.MakeContextCurrent()

	// initialize gl
	if err := gl.Init(); err != nil {
		log.Fatalln(err)
	}
	gl.Enable(gl.TEXTURE_2D)

	// run director
	director := NewDirector(window, audio)
	director.Start(paths)
}

// RunSpectator starts the GUI in spectator mode — it only renders the console's
// frame buffer. The game is advanced by HTTP commands, not by the GUI loop.
// It also periodically polls events so the window stays responsive.
func RunSpectator(romPath string, console *nes.Console) {
	// No audio in spectator mode (HTTP handler drives the emulation)
	portaudio.Initialize()
	defer portaudio.Terminate()

	if err := glfw.Init(); err != nil {
		log.Fatalln(err)
	}
	defer glfw.Terminate()

	glfw.WindowHint(glfw.ContextVersionMajor, 2)
	glfw.WindowHint(glfw.ContextVersionMinor, 1)
	window, err := glfw.CreateWindow(width*scale, height*scale, title+" [AI Spectator]", nil, nil)
	if err != nil {
		log.Fatalln(err)
	}
	window.MakeContextCurrent()

	if err := gl.Init(); err != nil {
		log.Fatalln(err)
	}
	gl.Enable(gl.TEXTURE_2D)

	texture := createTexture()
	gl.ClearColor(0, 0, 0, 1)

	// Render loop — display the console's current front buffer at ~30fps.
	// The game itself is driven by HTTP /step commands.
	for !window.ShouldClose() {
		gl.Clear(gl.COLOR_BUFFER_BIT)

		buf := console.Buffer()
		if buf != nil {
			gl.BindTexture(gl.TEXTURE_2D, texture)
			setTexture(buf)
			drawBuffer(window)
			gl.BindTexture(gl.TEXTURE_2D, 0)
		}

		window.SwapBuffers()
		glfw.PollEvents()
	}
}
