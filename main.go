package main

import (
	"context"
	"embed"
	"fmt"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"webbrute/backend/models"
	"webbrute/backend/services"
)

//go:embed all:frontend/dist
var assets embed.FS

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	fmt.Println("WebBrute started!")
}

func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, Welcome to WebBrute!", name)
}

type TargetService = services.TargetService
type TaskService = services.TaskService

func NewTargetService() *services.TargetService {
	return services.NewTargetService()
}

func NewTaskService() *services.TaskService {
	return services.NewTaskService()
}

type LogService struct{}

func NewLogService() *LogService {
	return &LogService{}
}

func (l *LogService) Info(msg string) {
	fmt.Printf("[INFO] %s %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
}

func (l *LogService) Error(msg string) {
	fmt.Printf("[ERROR] %s %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
}

func (l *LogService) Debug(msg string) {
	fmt.Printf("[DEBUG] %s %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
}

func main() {
	app := NewApp()

	targetService := NewTargetService()
	taskService := NewTaskService()
	logService := NewLogService()

	err := wails.Run(&options.App{
		Title:  "WebBrute - Web 弱口令爆破工具",
		Width:  1280,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
			targetService,
			taskService,
			logService,
		},
		Mac: &mac.Options{
			TitleBar: &mac.TitleBar{
				TitlebarAppearsTransparent: false,
				HideTitle:                  false,
			},
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

type CreateTaskRequest = models.CreateTaskRequest
type BruteTask = models.BruteTask
type Target = models.Target
