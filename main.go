package main

import (
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/fogleman/gg"
)

func main() {
	// Получаем текущее время
	now := time.Now()
	timeStr := now.Format("15:04:05")
	dateStr := now.Format("02.01.2006")

	// Создаем изображение
	width := 1920
	height := 1080
	dc := gg.NewContext(width, height)

	// Заливаем фон градиентом (от темно-синего к черному)
	gradient := gg.NewLinearGradient(0, 0, float64(width), float64(height))
	// Цвет #1a1a2e в RGB: (26, 26, 46)
	gradient.AddColorStop(0, color.RGBA{26, 26, 46, 255}) // #1a1a2e
	// Цвет #0f0f1e в RGB: (15, 15, 30)
	gradient.AddColorStop(1, color.RGBA{15, 15, 30, 255}) // #0f0f1e
	dc.SetFillStyle(gradient)
	dc.DrawRectangle(0, 0, float64(width), float64(height))
	dc.Fill()

	// Загружаем шрифт в зависимости от ОС для времени
	if !loadFont(dc, 120) {
		fmt.Println("Предупреждение: не удалось загрузить шрифт, используется встроенный")
	}

	// Рисуем время большими буквами в центре
	dc.SetRGB(0.4, 0.8, 1.0) // Светло-голубой цвет
	dc.DrawStringAnchored(timeStr, float64(width)/2, float64(height)/2-50, 0.5, 0.5)

	// Загружаем шрифт для даты
	if !loadFont(dc, 60) {
		fmt.Println("Предупреждение: не удалось загрузить шрифт для даты")
	}

	// Рисуем дату под временем
	dc.SetRGB(0.6, 0.9, 1.0) // Немного другой оттенок
	dc.DrawStringAnchored(dateStr, float64(width)/2, float64(height)/2+80, 0.5, 0.5)

	// Получаем путь к рабочему столу (кроссплатформенный)
	desktopPath, err := getDesktopPath()
	if err != nil {
		fmt.Printf("Ошибка получения пути к рабочему столу: %v\n", err)
		return
	}

	imagePath := filepath.Join(desktopPath, "wallpaper_time.png")

	// Сохраняем изображение
	err = dc.SavePNG(imagePath)
	if err != nil {
		fmt.Printf("Ошибка сохранения изображения: %v\n", err)
		return
	}

	fmt.Printf("Изображение создано: %s\n", imagePath)

	// Устанавливаем обои в зависимости от ОС
	err = setWallpaper(imagePath)
	if err != nil {
		fmt.Printf("Ошибка установки обоев: %v\n", err)
		fmt.Println("Попробуйте установить обои вручную, выбрав файл:", imagePath)
		return
	}

	fmt.Println("Обои успешно установлены!")
}

// getDesktopPath возвращает путь к рабочему столу в зависимости от ОС
func getDesktopPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	switch runtime.GOOS {
	case "windows":
		return filepath.Join(homeDir, "Desktop"), nil
	case "darwin": // macOS
		return filepath.Join(homeDir, "Desktop"), nil
	case "linux":
		// Проверяем переменные окружения для рабочего стола
		desktop := os.Getenv("XDG_DESKTOP_DIR")
		if desktop != "" {
			return desktop, nil
		}
		// Пробуем стандартные пути
		for _, path := range []string{
			filepath.Join(homeDir, "Desktop"),
			filepath.Join(homeDir, "Рабочий стол"),
		} {
			if _, err := os.Stat(path); err == nil {
				return path, nil
			}
		}
		return filepath.Join(homeDir, "Desktop"), nil
	default:
		return filepath.Join(homeDir, "Desktop"), nil
	}
}

// loadFont загружает шрифт в зависимости от ОС
// Возвращает true если шрифт успешно загружен, false в противном случае
func loadFont(dc *gg.Context, size float64) bool {
	var fontPaths []string

	switch runtime.GOOS {
	case "darwin": // macOS
		fontPaths = []string{
			"/System/Library/Fonts/Helvetica.ttc",
			"/System/Library/Fonts/Supplemental/Arial.ttf",
			"/Library/Fonts/Arial.ttf",
			"/System/Library/Fonts/Supplemental/Helvetica.ttc",
		}
	case "windows":
		windir := os.Getenv("WINDIR")
		if windir == "" {
			windir = "C:\\Windows"
		}
		fontPaths = []string{
			filepath.Join(windir, "Fonts", "arial.ttf"),
			filepath.Join(windir, "Fonts", "calibri.ttf"),
			filepath.Join(windir, "Fonts", "segoeui.ttf"),
		}
	case "linux":
		fontPaths = []string{
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
			"/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
			"/usr/share/fonts/truetype/noto/NotoSans-Regular.ttf",
			"/usr/share/fonts/TTF/DejaVuSans.ttf",
			"/usr/share/fonts/truetype/ubuntu/Ubuntu-R.ttf",
		}
	default:
		// Пробуем стандартные пути
		fontPaths = []string{
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		}
	}

	// Пробуем загрузить шрифт из списка
	for _, fontPath := range fontPaths {
		if _, err := os.Stat(fontPath); err == nil {
			if err := dc.LoadFontFace(fontPath, size); err == nil {
				return true
			}
		}
	}

	// Если ни один шрифт не найден, пробуем использовать встроенный шрифт
	// Библиотека gg имеет встроенный шрифт, который будет использован автоматически
	// Просто не устанавливаем шрифт явно
	return false
}

// setWallpaper устанавливает обои в зависимости от ОС
func setWallpaper(imagePath string) error {
	// Преобразуем путь в абсолютный
	absPath, err := filepath.Abs(imagePath)
	if err != nil {
		return fmt.Errorf("ошибка получения абсолютного пути: %v", err)
	}

	switch runtime.GOOS {
	case "darwin": // macOS
		return setWallpaperMacOS(absPath)
	case "windows":
		return setWallpaperWindows(absPath)
	case "linux":
		return setWallpaperLinux(absPath)
	default:
		return fmt.Errorf("неподдерживаемая операционная система: %s", runtime.GOOS)
	}
}

// setWallpaperMacOS устанавливает обои на macOS
func setWallpaperMacOS(imagePath string) error {
	// Экранируем путь для AppleScript
	escapedPath := strings.ReplaceAll(imagePath, "\\", "\\\\")
	escapedPath = strings.ReplaceAll(escapedPath, "\"", "\\\"")

	script := fmt.Sprintf(`tell application "System Events" to tell every desktop to set picture to "%s"`, escapedPath)
	cmd := exec.Command("osascript", "-e", script)
	return cmd.Run()
}

// setWallpaperWindows устанавливает обои на Windows
func setWallpaperWindows(imagePath string) error {
	// Используем PowerShell для установки обоев
	// Преобразуем путь в формат Windows
	winPath := strings.ReplaceAll(imagePath, "/", "\\")

	psScript := fmt.Sprintf(`Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;
public class Wallpaper {
    [DllImport("user32.dll", CharSet=CharSet.Auto)]
    public static extern int SystemParametersInfo(int uAction, int uParam, string lpvParam, int fuWinIni);
    public static void SetWallpaper(string path) {
        SystemParametersInfo(20, 0, path, 3);
    }
}
"@; [Wallpaper]::SetWallpaper("%s")`, winPath)

	cmd := exec.Command("powershell", "-Command", psScript)
	return cmd.Run()
}

// setWallpaperLinux устанавливает обои на Linux
func setWallpaperLinux(imagePath string) error {
	// Пробуем разные методы для разных окружений рабочего стола
	methods := []func(string) error{
		// GNOME (gsettings)
		func(path string) error {
			cmd := exec.Command("gsettings", "set", "org.gnome.desktop.background", "picture-uri", "file://"+path)
			return cmd.Run()
		},
		// KDE (qdbus)
		func(path string) error {
			cmd := exec.Command("qdbus", "org.kde.plasmashell", "/PlasmaShell", "org.kde.PlasmaShell.evaluateScript",
				fmt.Sprintf(`var allDesktops = desktops(); for (i=0;i<allDesktops.length;i++) { d = allDesktops[i]; d.wallpaperPlugin = "org.kde.image"; d.currentConfigGroup = Array("Wallpaper", "org.kde.image", "General"); d.writeConfig("Image", "file://%s") }`, path))
			return cmd.Run()
		},
		// XFCE (xfconf-query)
		func(path string) error {
			cmd := exec.Command("xfconf-query", "-c", "xfce4-desktop", "-p", "/backdrop/screen0/monitor0/workspace0/last-image", "-s", path)
			return cmd.Run()
		},
		// MATE (gsettings)
		func(path string) error {
			cmd := exec.Command("gsettings", "set", "org.mate.background", "picture-filename", path)
			return cmd.Run()
		},
		// Cinnamon (gsettings)
		func(path string) error {
			cmd := exec.Command("gsettings", "set", "org.cinnamon.desktop.background", "picture-uri", "file://"+path)
			return cmd.Run()
		},
		// feh (легковесный менеджер окон)
		func(path string) error {
			cmd := exec.Command("feh", "--bg-scale", path)
			return cmd.Run()
		},
		// nitrogen (для Openbox и других)
		func(path string) error {
			cmd := exec.Command("nitrogen", "--set-scaled", path)
			return cmd.Run()
		},
		// xsetroot (для минималистичных окружений)
		func(path string) error {
			// xsetroot не поддерживает изображения напрямую, пропускаем
			return fmt.Errorf("xsetroot не поддерживает изображения")
		},
	}

	// Пробуем каждый метод до первого успешного
	for _, method := range methods {
		if err := method(imagePath); err == nil {
			return nil
		}
	}

	return fmt.Errorf("не удалось установить обои: ни один метод не сработал")
}
