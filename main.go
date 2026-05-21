package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gonutz/wui/v2"
)

// AppState stores persistent application settings
type AppState struct {
	BackgroundColor string `json:"background_color"`
	ForegroundColor string `json:"foreground_color"`
	AsciiChars      string `json:"ascii_chars"`
	SelectedShape   int    `json:"selected_shape"`
}

func main() {
	// Get executable directory and path
	exePath, err := os.Executable()
	if err != nil {
		exePath = "ascii_renderer"
	}
	exeDir := filepath.Dir(exePath)
	exeBase := strings.TrimSuffix(filepath.Base(exePath), filepath.Ext(exePath))
	configPath := filepath.Join(exeDir, exeBase+".json")

	// Load or create default app state
	appState := loadAppState(configPath)

	window := wui.NewWindow()
	window.SetInnerSize(400, 460)
	window.SetTitle("ASCII Donut Family")
	window.SetResizable(false)
	window.SetHasMaxButton(false)
	window.SetPosition(300, 30)

	bgColor, _ := parseHexColor(appState.BackgroundColor)
	shapeCol, _ := parseHexColor(appState.ForegroundColor)
	asciiChars := []byte(appState.AsciiChars)
	if len(asciiChars) == 0 {
		asciiChars = []byte{'.', ',', '-', '~', ':', ';', '=', '!', '*', '#', '$', '@'}
	}

	mainPanel := wui.NewPanel()
	mainPanel.SetBounds(0, 0, 400, 400)

	paintBox := wui.NewPaintBox()
	paintBox.SetBounds(0, 0, 400, 400)

	font, _ := wui.NewFont(wui.FontDesc{Name: "Consolas", Height: -11})
	window.SetFont(font)

	// Lock-free double buffer pointer
	var currentFrame atomic.Value
	currentFrame.Store(&[22]string{})

	var A, B float64 = 0, 0
	var currentShape int32 = int32(appState.SelectedShape)

	// Input panel
	inputPanel := wui.NewPanel()
	inputPanel.SetBounds(0, 400, 400, 100)

	bgLabel := wui.NewLabel()
	bgLabel.SetText("Background")
	bgLabel.SetBounds(10, 5, 60, 20)

	bgInput := wui.NewEditLine()
	bgInput.SetBounds(80, 5, 60, 20)
	bgInput.SetText(appState.BackgroundColor)

	colorLabel := wui.NewLabel()
	colorLabel.SetText("Foreground")
	colorLabel.SetBounds(10, 30, 90, 20)

	colorInput := wui.NewEditLine()
	colorInput.SetBounds(80, 30, 60, 20)
	colorInput.SetText(appState.ForegroundColor)

	asciiInput := wui.NewEditLine()
	asciiInput.SetBounds(150, 30, 240, 20)
	asciiInput.SetText(appState.AsciiChars)

	shapeCombo := wui.NewComboBox()
	shapeCombo.SetBounds(210, 5, 180, 25)
	shapeCombo.SetItems([]string{"Donut", "Cube", "Cylinder", "Sphere", "3D-Heart", "Cone"})
	shapeCombo.SetSelectedIndex(appState.SelectedShape)
	shapeCombo.SetOnChange(func(newIndex int) {
		atomic.StoreInt32(&currentShape, int32(newIndex))
		appState.SelectedShape = newIndex
		saveAppState(configPath, appState)
	})

	applyButton := wui.NewButton()
	applyButton.SetText("Apply")
	applyButton.SetBounds(150, 4, 50, 23)

	applyButton.SetOnClick(func() {
		// Update colors
		if newBgColor, err := parseHexColor(bgInput.Text()); err == nil {
			bgColor = newBgColor
			appState.BackgroundColor = bgInput.Text()
		} else {
			wui.MessageBoxError("Error", "Invalid background color hex format.")
		}

		if newColor, err := parseHexColor(colorInput.Text()); err == nil {
			shapeCol = newColor
			appState.ForegroundColor = colorInput.Text()
		} else {
			wui.MessageBoxError("Error", "Invalid shape color hex format.")
		}

		// Update ASCII chars
		newAsciiChars := asciiInput.Text()
		if len(newAsciiChars) >= 2 {
			appState.AsciiChars = newAsciiChars
			asciiChars = []byte(newAsciiChars)
		} else {
			wui.MessageBoxError("Error", "ASCII chars must have at least 2 characters.")
		}

		saveAppState(configPath, appState)
		paintBox.Paint()
	})

	// Optimized animation loop
	go func() {
		ticker := time.NewTicker(time.Millisecond * 33) // ~30 FPS
		defer ticker.Stop()

		zBuffer := make([]float64, 1760)
		charBuffer := make([]byte, 1760)

		for range ticker.C {
			for i := range zBuffer {
				zBuffer[i] = 0
				charBuffer[i] = ' '
			}

			shapeType := atomic.LoadInt32(&currentShape)
			sinA, cosA := math.Sin(A), math.Cos(A)
			sinB, cosB := math.Sin(B), math.Cos(B)

			// Route execution to specific shape functions
			switch shapeType {
			case 0:
				renderDonut(zBuffer, charBuffer, asciiChars, sinA, cosA, sinB, cosB)
			case 1:
				renderCube(zBuffer, charBuffer, asciiChars, sinA, cosA, sinB, cosB)
			case 2:
				renderCylinder(zBuffer, charBuffer, asciiChars, sinA, cosA, sinB, cosB)
			case 3:
				renderSphere(zBuffer, charBuffer, asciiChars, sinA, cosA, sinB, cosB)
			case 4:
				renderHeart(zBuffer, charBuffer, asciiChars, sinA, cosA, sinB, cosB)
			case 5:
				renderCone(zBuffer, charBuffer, asciiChars, sinA, cosA, sinB, cosB)
			}

			var frame [22]string
			for y := 0; y < 22; y++ {
				frame[y] = string(charBuffer[y*80 : y*80+80])
			}
			currentFrame.Store(&frame)

			A += 0.04
			B += 0.02

			paintBox.Paint()
		}
	}()

	paintBox.SetOnPaint(func(canvas *wui.Canvas) {
		canvas.FillRect(0, 0, 400, 400, bgColor)

		startX := -40
		startY := 68

		frame := currentFrame.Load().(*[22]string)
		for i := 0; i < 22; i++ {
			if frame[i] != "" {
				canvas.TextOut(startX, startY+i*12, frame[i], shapeCol)
			}
		}
	})

	mainPanel.Add(paintBox)
	inputPanel.Add(bgLabel)
	inputPanel.Add(bgInput)
	inputPanel.Add(colorLabel)
	inputPanel.Add(colorInput)
	inputPanel.Add(asciiInput)
	inputPanel.Add(shapeCombo)
	inputPanel.Add(applyButton)

	window.Add(mainPanel)
	window.Add(inputPanel)
	window.Show()
}

// loadAppState loads application state from JSON file
func loadAppState(configPath string) *AppState {
	state := &AppState{
		BackgroundColor: "000000",
		ForegroundColor: "FFFFFF",
		AsciiChars:      ".,-~:;=!*#$@",
		SelectedShape:   0,
	}

	file, err := os.Open(configPath)
	if err != nil {
		// File doesn't exist, create default
		saveAppState(configPath, state)
		return state
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(state); err != nil {
		fmt.Println("Error loading config:", err)
		saveAppState(configPath, state)
	}

	return state
}

// saveAppState saves application state to JSON file
func saveAppState(configPath string, state *AppState) {
	file, err := os.Create(configPath)
	if err != nil {
		fmt.Println("Error creating config file:", err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(state); err != nil {
		fmt.Println("Error saving config:", err)
	}
}

// parseHexColor parses hex color string to wui.Color
func parseHexColor(hex string) (wui.Color, error) {
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		return wui.RGB(0, 0, 0), fmt.Errorf("invalid hex length")
	}
	r, err := strconv.ParseUint(hex[0:2], 16, 8)
	if err != nil {
		return wui.RGB(0, 0, 0), err
	}
	g, err := strconv.ParseUint(hex[2:4], 16, 8)
	if err != nil {
		return wui.RGB(0, 0, 0), err
	}
	b, err := strconv.ParseUint(hex[4:6], 16, 8)
	if err != nil {
		return wui.RGB(0, 0, 0), err
	}
	return wui.RGB(uint8(r), uint8(g), uint8(b)), nil
}

// Universal optimized projection pipeline
func projectAndRender(px, py, pz, nx, ny, nz, sinA, cosA, sinB, cosB float64, zBuffer []float64, charBuffer []byte, asciiChars []byte) {
	// 1. Rotate around X-axis
	py1 := py*cosA - pz*sinA
	pz1 := py*sinA + pz*cosA
	ny1 := ny*cosA - nz*sinA
	nz1 := ny*sinA + nz*cosA

	// 2. Rotate around Z-axis
	px2 := px*cosB - py1*sinB
	py2 := px*sinB + py1*cosB
	pz2 := pz1
	ny2 := nx*sinB + ny1*cosB
	nz2 := nz1

	// Camera distance positioning
	zCam := pz2 + 5.0
	if zCam <= 0 {
		return
	}
	D := 1.0 / zCam

	// Transform coordinates to layout space (80x22 grid ratio layout)
	xScr := int(40 + 30*D*px2)
	yScr := int(12 + 15*D*py2)
	idx := xScr + 80*yScr

	if xScr >= 0 && xScr < 80 && yScr >= 0 && yScr < 22 {
		// Shading algorithm incorporating ambient light mapping for non-visible backfaces
		dot := (ny2 - nz2) / 1.41421356
		intensity := 0.15 + 0.85*((dot+1.0)/2.0)

		charIdx := int(intensity * float64(len(asciiChars)-1))
		if charIdx > len(asciiChars)-1 {
			charIdx = len(asciiChars) - 1
		}
		if charIdx < 0 {
			charIdx = 0
		}

		if D > zBuffer[idx] {
			zBuffer[idx] = D
			charBuffer[idx] = asciiChars[charIdx]
		}
	}
}

// --- Separated Shape Generators ---

func renderDonut(zBuffer []float64, charBuffer []byte, asciiChars []byte, sinA, cosA, sinB, cosB float64) {
	for j := 0.0; j < 2*math.Pi; j += 0.05 {
		for i := 0.0; i < 2*math.Pi; i += 0.02 {
			R, r := 2.0, 1.0
			px := (R + r*math.Cos(j)) * math.Cos(i)
			py := (R + r*math.Cos(j)) * math.Sin(i)
			pz := r * math.Sin(j)
			nx, ny, nz := math.Cos(j)*math.Cos(i), math.Cos(j)*math.Sin(i), math.Sin(j)
			projectAndRender(px, py, pz, nx, ny, nz, sinA, cosA, sinB, cosB, zBuffer, charBuffer, asciiChars)
		}
	}
}

func renderCube(zBuffer []float64, charBuffer []byte, asciiChars []byte, sinA, cosA, sinB, cosB float64) {
	s := 1.5
	steps := 30 // Uniform rendering layout
	for iu := 0; iu <= steps; iu++ {
		u := -1.0 + 2.0*float64(iu)/float64(steps)
		for iv := 0; iv <= steps; iv++ {
			v := -1.0 + 2.0*float64(iv)/float64(steps)

			// Render Front Face / Back Face
			projectAndRender(u*s, v*s, s, 0, 0, 1, sinA, cosA, sinB, cosB, zBuffer, charBuffer, asciiChars)
			projectAndRender(u*s, v*s, -s, 0, 0, -1, sinA, cosA, sinB, cosB, zBuffer, charBuffer, asciiChars)
			// Top Face / Bottom Face
			projectAndRender(u*s, s, v*s, 0, 1, 0, sinA, cosA, sinB, cosB, zBuffer, charBuffer, asciiChars)
			projectAndRender(u*s, -s, v*s, 0, -1, 0, sinA, cosA, sinB, cosB, zBuffer, charBuffer, asciiChars)
			// Right Face / Left Face
			projectAndRender(s, u*s, v*s, 1, 0, 0, sinA, cosA, sinB, cosB, zBuffer, charBuffer, asciiChars)
			projectAndRender(-s, u*s, v*s, -1, 0, 0, sinA, cosA, sinB, cosB, zBuffer, charBuffer, asciiChars)
		}
	}
}

func renderCylinder(zBuffer []float64, charBuffer []byte, asciiChars []byte, sinA, cosA, sinB, cosB float64) {
	for j := 0.0; j < 2*math.Pi; j += 0.05 {
		for i := 0.0; i < 2*math.Pi; i += 0.03 {
			v := (i / math.Pi) - 1
			px, py, pz := 1.5*math.Cos(j), 2.0*v, 1.5*math.Sin(j)
			nx, ny, nz := math.Cos(j), 0.0, math.Sin(j)
			projectAndRender(px, py, pz, nx, ny, nz, sinA, cosA, sinB, cosB, zBuffer, charBuffer, asciiChars)
		}
	}
}

func renderSphere(zBuffer []float64, charBuffer []byte, asciiChars []byte, sinA, cosA, sinB, cosB float64) {
	for j := 0.0; j < 2*math.Pi; j += 0.05 {
		for i := 0.0; i < 2*math.Pi; i += 0.02 {
			u := j / 2
			px := 2.0 * math.Sin(u) * math.Cos(i)
			py := 2.0 * math.Sin(u) * math.Sin(i)
			pz := 2.0 * math.Cos(u)
			nx, ny, nz := px/2.0, py/2.0, pz/2.0
			projectAndRender(px, py, pz, nx, ny, nz, sinA, cosA, sinB, cosB, zBuffer, charBuffer, asciiChars)
		}
	}
}

func renderHeart(zBuffer []float64, charBuffer []byte, asciiChars []byte, sinA, cosA, sinB, cosB float64) {
	scale := 0.15 // Adjust this value to change heart size (0.1 = original, 0.25 = 2.5x larger)
	
	for j := 0.0; j < 2*math.Pi; j += 0.05 {
		for i := 0.0; i < 2*math.Pi; i += 0.02 {
			u := j / 2
			hX := 16 * math.Pow(math.Sin(i), 3)
			hY := 13*math.Cos(i) - 5*math.Cos(2*i) - 2*math.Cos(3*i) - math.Cos(4*i)

			px := scale * hX * math.Cos(u)
			pz := scale * hX * math.Sin(u)
			py := -scale * hY

			var nx, ny, nz float64
			lenSq := math.Sqrt(px*px + py*py + pz*pz)
			if lenSq > 0 {
				nx, ny, nz = px/lenSq, py/lenSq, pz/lenSq
			}
			projectAndRender(px, py, pz, nx, ny, nz, sinA, cosA, sinB, cosB, zBuffer, charBuffer, asciiChars)
		}
	}
}

func renderCone(zBuffer []float64, charBuffer []byte, asciiChars []byte, sinA, cosA, sinB, cosB float64) {
	for j := 0.0; j < 2*math.Pi; j += 0.05 {
		for i := 0.0; i < 2*math.Pi; i += 0.02 {
			v := i / (2 * math.Pi)
			R := 2.0 * (1 - v)
			px, py, pz := R*math.Cos(j), 3.0*(v-0.5), R*math.Sin(j)
			nx, ny, nz := math.Cos(j), 0.6, math.Sin(j)

			lenSq := math.Sqrt(nx*nx + ny*ny + nz*nz)
			if lenSq > 0 {
				nx, ny, nz = nx/lenSq, ny/lenSq, nz/lenSq
			}
			projectAndRender(px, py, pz, nx, ny, nz, sinA, cosA, sinB, cosB, zBuffer, charBuffer, asciiChars)
		}
	}
}