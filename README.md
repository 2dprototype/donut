# ASCII Donut Family

A real-time 3D ASCII art renderer for Windows, featuring multiple 3D shapes rendered with customizable ASCII characters and colors. This is just a fun little project.

## Features

- **6 Interactive 3D Shapes** – Donut, Cube, Cylinder, Sphere, 3D-Heart, and Cone
- **Real-time Animation** – Smooth rotation at ~30 FPS
- **Customizable ASCII Characters** – Choose any character set for shading
- **Color Picker** – Customize background and foreground colors (hex format)
- **Persistent Settings** – Saves your preferences to a JSON file
- **Optimized Rendering** – Lock-free double buffering for smooth visuals

## Screenshots

![SS](preview/1.png)
![SS](preview/2.png)
![SS](preview/3.png)

## Requirements

- Windows operating system
- No external dependencies – the executable is self-contained

## Installation

1. Download the latest release from the Releases page
2. Run `donut.exe`
3. Settings are automatically saved to `donut.json` in the same directory

## Usage

### Controls

| Control | Description |
|---------|-------------|
| **Shape Dropdown** | Select which 3D shape to display |
| **Background** | Enter hex color (e.g., `000000` for black) |
| **Foreground** | Enter hex color (e.g., `FFFFFF` for white) |
| **ASCII Chars** | Customize the character set for shading (minimum 2 characters) |
| **Apply Button** | Apply your changes |

### Example ASCII Character Sets

- Default: `.,-~:;=!*#$@`
- High contrast: ` .:-=+*#%@`
- Minimal: ` .oO0`
- Custom: Any sequence of characters (darker = denser characters)


### Dependencies

- [gonutz/wui/v2](https://github.com/gonutz/wui) – Windows GUI framework

```bash
go get github.com/gonutz/wui/v2
```


## How It Works

The application uses a 3D projection pipeline:

1. **Shape Generation** – Each shape is generated as a mesh of points with normals
2. **Rotation** – Points are rotated around X and Z axes
3. **Projection** – 3D points are projected onto a 2D canvas (80×22 grid)
4. **Shading** – Dot product between normal and light direction determines intensity
5. **ASCII Mapping** – Intensity values map to characters in your custom set
6. **Rendering** – The frame is drawn to the window using double buffering

## Performance

- ~30 FPS animation loop
- Pre-allocated buffers for zero garbage collection
- Lock-free atomic pointer for frame sharing between goroutines
- Optimized projection pipeline


MIT License – see [LICENSE](LICENSE) file for details.

## Acknowledgments

- Inspired by the classic "donut.c" by Andy Sloane
- Built with the gonutz/wui framework