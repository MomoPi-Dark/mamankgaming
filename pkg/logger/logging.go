package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"runtime/debug"
	"slices"
	"strings"
	"sync"

	"github.com/fatih/color"
)

/* =======================
   Log Level
======================= */

type LogLevel int

const (
	Trace LogLevel = (iota + 1) * 10
	Debug
	Info
	Warn
	Error
	Fatal
	Panic
)

func (l LogLevel) String() string {
	switch l {
	case Trace:
		return "trace"
	case Debug:
		return "debug"
	case Info:
		return "info"
	case Warn:
		return "warn"
	case Error:
		return "error"
	case Fatal:
		return "fatal"
	case Panic:
		return "panic"
	default:
		return "info"
	}
}

func (l LogLevel) Color() color.Attribute {
	switch l {
	case Trace:
		return color.FgCyan
	case Debug:
		return color.FgMagenta
	case Info:
		return color.FgHiBlue
	case Warn:
		return color.FgYellow
	case Error:
		return color.FgRed
	case Fatal:
		return color.FgHiRed
	case Panic:
		return color.FgHiYellow
	default:
		return color.FgWhite
	}
}

/* =======================
   Config
======================= */

type LoggerConfig struct {
	TimeFormat  TimeFormat
	Prefix      string
	PrefixColor color.Attribute
	Level       LogLevel
	LogFile     *os.File
	HostName    bool
	Pid         bool
}

/* =======================
   Field (ORDERED)
======================= */

type Field struct {
	Key   string
	Value any
}

var fieldsIgnored = []string{
	"time",
	"level",
	"msg",
}

/* =======================
   Logger
======================= */

type Logger struct {
	config   *LoggerConfig
	logger   *log.Logger
	writer   io.Writer
	fields   []Field
	hostname string
	pid      int
	mu       sync.Mutex
}

/* =======================
   Constructor
======================= */

func NewLogger(cfg *LoggerConfig) *Logger {
	if cfg == nil {
		cfg = &LoggerConfig{}
	}

	if cfg.TimeFormat == "" {
		cfg.TimeFormat = Layout
	}
	if cfg.Level == 0 {
		cfg.Level = Info
	}

	var writer io.Writer = os.Stdout
	if cfg.LogFile != nil {
		writer = io.MultiWriter(os.Stdout, cfg.LogFile)
	}

	stdLogger := log.New(writer, "", 0)

	hostname, _ := os.Hostname()

	return &Logger{
		config:   cfg,
		logger:   stdLogger,
		writer:   writer,
		fields:   nil,
		hostname: hostname,
		pid:      os.Getpid(),
		mu:       sync.Mutex{},
	}
}

/* =======================
   Helpers
======================= */

func (l *Logger) canLog(level LogLevel) bool {
	if l == nil || l.config == nil {
		return false
	}

	return level >= l.config.Level
}

func (l *Logger) color(c color.Attribute) *color.Color {
	return color.New(c)
}

/* =======================
   Child Logger
======================= */

func (l *Logger) With(fields map[string]any) *Logger {
	newFields := make([]Field, 0, len(l.fields)+len(fields))
	if len(l.fields) > 0 {
		newFields = append(newFields, l.fields...)
	}

	for k, v := range fields {
		if slices.Contains(fieldsIgnored, k) {
			continue
		}

		replaced := false

		for i := range newFields {
			if newFields[i].Key == k {
				newFields[i].Value = v
				replaced = true
				break
			}
		}

		if !replaced {
			newFields = append(newFields, Field{
				Key:   k,
				Value: v,
			})
		}
	}

	return &Logger{
		config:   l.config,
		logger:   l.logger,
		writer:   l.writer,
		fields:   newFields,
		hostname: l.hostname,
		pid:      l.pid,
	}
}

func (l *Logger) WithField(key string, value any) *Logger {
	return l.With(map[string]any{key: value})
}

func (l *Logger) WithPrefix(prefix string) *Logger {
	newCfg := *l.config
	newCfg.Prefix = prefix

	return &Logger{
		config: &newCfg,
		logger: l.logger,
		writer: l.writer,
		fields: l.fields,
	}
}

func (l *Logger) WithPrefixColor(c color.Attribute) *Logger {
	newCfg := *l.config
	newCfg.PrefixColor = c

	return &Logger{
		config: &newCfg,
		logger: l.logger,
		writer: l.writer,
		fields: l.fields,
	}
}

func (l *Logger) WithLogFile(f *os.File) *Logger {
	newCfg := *l.config
	newCfg.LogFile = f

	var writer io.Writer = os.Stdout
	if newCfg.LogFile != nil {
		writer = io.MultiWriter(os.Stdout, newCfg.LogFile)
	}

	stdLogger := log.New(writer, "", 0)

	return &Logger{
		config: &newCfg,
		logger: stdLogger,
		writer: writer,
		fields: l.fields,
	}
}

/* =======================
   Log with Debug Block
======================= */

func (l *Logger) logWithDebugError(
	level LogLevel,
	message string,
	debugBlock string,
) {
	if !l.canLog(level) {
		return
	}

	t := l.config.TimeFormat.Now()
	var b strings.Builder

	if l.config.HostName {
		b.WriteString(l.color(color.FgHiMagenta).Sprintf("[%s]", l.hostname))
		b.WriteString(" ")
	}
	if l.config.Pid {
		b.WriteString(l.color(color.FgHiGreen).Sprintf("[pid:%d]", l.pid))
		b.WriteString(" ")
	}

	b.WriteString(l.color(level.Color()).Sprintf("[%s]", level))
	b.WriteString(" ")
	b.WriteString(l.color(color.FgHiYellow).Sprintf("[%s]", t))

	if l.config.Prefix != "" {
		pc := l.config.PrefixColor
		if pc == 0 {
			pc = color.FgHiGreen
		}
		b.WriteString(" ")
		b.WriteString(l.color(pc).Sprintf("[%s]", l.config.Prefix))
	}

	b.WriteString(" - ")
	b.WriteString(message)

	if debugBlock != "" {
		b.WriteString("\n")
		b.WriteString(l.color(color.FgHiBlack).Sprint(debugBlock))
	}

	l.logger.Print(b.String())
}

func formatFatalDebug(err error) string {
	if err == nil {
		return ""
	}

	var b strings.Builder

	b.WriteString("fatal error : ")
	b.WriteString(err.Error())

	b.WriteString("\n-------------------- stack trace --------------------\n")

	// stack trace
	b.Write(debug.Stack())

	// final
	b.WriteString("\n-----------------------------------------------------")

	return b.String()
}

func formatPanicDebug(v any) string {
	var b strings.Builder

	b.WriteString("panic : ")

	switch val := v.(type) {
	case error:
		b.WriteString(val.Error())
	case string:
		b.WriteString(val)
	default:
		b.WriteString(fmt.Sprintf("%v", val))
	}

	b.WriteString("\n\n")
	b.Write(debug.Stack())

	return b.String()
}

/* =======================
   Core Log
======================= */

func (l *Logger) log(level LogLevel, message string) {
	if !l.canLog(level) {
		return
	}

	t := l.config.TimeFormat.Now()

	var b strings.Builder
	if l.config.HostName {
		b.WriteString(l.color(color.FgHiMagenta).Sprintf("[%s]", l.hostname))
		b.WriteString(" ")
	}
	if l.config.Pid {
		b.WriteString(l.color(color.FgHiGreen).Sprintf("[pid:%d]", l.pid))
		b.WriteString(" ")
	}

	b.WriteString(l.color(level.Color()).Sprintf("[%s]", level))
	b.WriteString(" ")
	b.WriteString(l.color(color.FgHiYellow).Sprintf("[%s]", t))

	if l.config.Prefix != "" {
		pc := l.config.PrefixColor
		if pc == 0 {
			pc = color.FgHiGreen
		}
		b.WriteString(" ")
		b.WriteString(l.color(pc).Sprintf("[%s]", l.config.Prefix))
	}

	b.WriteString(" - ")
	b.WriteString(message)

	// align fields
	maxKey := 0
	for _, f := range l.fields {
		if len(f.Key) > maxKey {
			maxKey = len(f.Key)
		}
	}

	for _, f := range l.fields {
		b.WriteString("\n\t")
		b.WriteString(f.Key)
		b.WriteString(strings.Repeat(" ", maxKey-len(f.Key)))
		b.WriteString(" : ")

		switch v := f.Value.(type) {
		case string:
			b.WriteString(l.color(color.FgWhite).Sprintf("\"%s\"", v))
		case int, int64, float64, bool:
			b.WriteString(l.color(color.FgYellow).Sprint(v))
		case nil:
			b.WriteString(l.color(color.FgBlue).Sprint("null"))
		default:
			b.WriteString(l.color(color.FgWhite).Sprint(v))
		}
	}

	l.logger.Print(b.String())
}

/* =======================
   Public API
======================= */

func (l *Logger) Log(msg ...any) {
	l.logger.Print(msg...)
}

func (l *Logger) Fatal(err error, msg string) {
	l.logWithDebugError(
		Fatal,
		msg,
		formatFatalDebug(err),
	)
	os.Exit(1)
}

func (l *Logger) Fatalf(err error, format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	l.logWithDebugError(
		Fatal,
		msg,
		formatFatalDebug(err),
	)
	os.Exit(1)
}

func (l *Logger) Panic(v any, msg string) {
	l.logWithDebugError(
		Panic,
		msg,
		formatPanicDebug(v),
	)
	os.Exit(1)
}
func (l *Logger) Panicf(v any, format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	l.logWithDebugError(
		Panic,
		msg,
		formatPanicDebug(v),
	)
	os.Exit(1)
}

func (l *Logger) Error(msg string) {
	l.log(Error, msg)
}

func (l *Logger) Errorf(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	l.log(Error, msg)
}

func (l *Logger) Warn(msg string) {
	l.log(Warn, msg)
}

func (l *Logger) Warnf(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	l.log(Warn, msg)
}

func (l *Logger) Info(msg string) {
	l.log(Info, msg)
}

func (l *Logger) Infof(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	l.log(Info, msg)
}

func (l *Logger) Debug(msg string) {
	l.log(Debug, msg)
}

func (l *Logger) Debugf(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	l.log(Debug, msg)
}

func (l *Logger) Trace(msg string) {
	l.log(Trace, msg)
}

func (l *Logger) Tracef(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	l.log(Trace, msg)
}
