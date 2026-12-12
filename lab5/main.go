package main

import "fmt"

// Proxy
type Database interface {
	Query(sql string)
}

type RealDatabase struct{}

func (d RealDatabase) Query(sql string) {
	fmt.Println("Выполняется запрос:", sql)
}

type DatabaseProxy struct {
	database  Database
	hasAccess bool
}

func NewDatabaseProxy(d Database, hasAccess bool) *DatabaseProxy {
	return &DatabaseProxy{database: d, hasAccess: hasAccess}
}

func (p *DatabaseProxy) Query(sql string) {
	if !p.hasAccess {
		fmt.Println("Доступ запрещён")
		return
	}
	p.database.Query(sql)
}

// Adapter
type Logger interface {
	Log(message string)
}

type ExternalLogger struct{}

func (l ExternalLogger) LogMessage(message string) {
	fmt.Println("Внешний лог:", message)
}

type LoggerAdapter struct {
	externalLogger ExternalLogger
}

func (a LoggerAdapter) Log(message string) {
	a.externalLogger.LogMessage(message)
}

// Bridge
type Device interface {
	Print(data string)
}

type Monitor struct{}

func (m Monitor) Print(data string) {
	fmt.Println("Монитор:", data)
}

type Printer struct{}

func (Printer) Print(data string) {
	fmt.Println("Принтер:", data)
}

type Output interface {
	Render(data string)
}

type TextOutput struct {
	device Device
}

func (o TextOutput) Render(data string) {
	o.device.Print("Текст: " + data)
}

type ImageOutput struct {
	device Device
}

func (o ImageOutput) Render(data string) {
	o.device.Print("Изображение: [двоичные данные: " + data + "]")
}

func main() {
	fmt.Println("Прокси:")
	database := RealDatabase{}
	var userDB Database = NewDatabaseProxy(database, false)
	var adminDB Database = NewDatabaseProxy(database, true)
	query := "SELECT * FROM users"
	userDB.Query(query)
	adminDB.Query(query)

	fmt.Println("Мост:")
	var textOnMonitor Output = TextOutput{device: Monitor{}}
	var textOnPrinter Output = TextOutput{device: Printer{}}
	var imageOnMonitor Output = ImageOutput{device: Monitor{}}
	textOnMonitor.Render("Hello, World!")
	textOnPrinter.Render("Hello, World!")
	imageOnMonitor.Render("110100100")

	fmt.Println("Адаптер:")
	var logger Logger = LoggerAdapter{externalLogger: ExternalLogger{}}
	logger.Log("Тестовое сообщение")
}
