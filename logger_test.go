package lgr

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoggerNoDbg(t *testing.T) {
	tbl := []struct {
		format     string
		args       []any
		rout, rerr string
	}{
		{"aaa", []any{}, "2018/01/07 13:02:34.000 INFO  aaa\n", ""},
		{"DEBUG something 123 %s", []any{"aaa"}, "", ""},
		{"[DEBUG] something 123 %s", []any{"aaa"}, "", ""},
		{"INFO something 123 %s", []any{"aaa"}, "2018/01/07 13:02:34.000 INFO  something 123 aaa\n", ""},
		{"[INFO] something 123 %s", []any{"aaa"}, "2018/01/07 13:02:34.000 INFO  something 123 aaa\n", ""},
		{"[INFO] something 123 %s", []any{"aaa\n"}, "2018/01/07 13:02:34.000 INFO  something 123 aaa\n", ""},
		{"blah something 123 %s", []any{"aaa"}, "2018/01/07 13:02:34.000 INFO  blah something 123 aaa\n", ""},
		{"WARN something 123 %s", []any{"aaa"}, "2018/01/07 13:02:34.000 WARN  something 123 aaa\n", ""},
		{"ERROR something 123 %s", []any{"aaa"}, "2018/01/07 13:02:34.000 ERROR something 123 aaa\n",
			"2018/01/07 13:02:34.000 ERROR something 123 aaa\n"},
	}
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Out(rout), Err(rerr), Msec)
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	for i, tt := range tbl {
		tt := tt
		rout.Reset()
		rerr.Reset()
		t.Run(fmt.Sprintf("check-%d", i), func(t *testing.T) {
			l.Logf(tt.format, tt.args...)
			assert.Equal(t, tt.rout, rout.String())
			assert.Equal(t, tt.rerr, rerr.String())
		})
	}
}

func TestLoggerWithDbg(t *testing.T) {
	tbl := []struct {
		format     string
		args       []any
		rout, rerr string
	}{
		{"aaa", []any{},
			"2018/01/07 13:02:34.123 INFO  (" + testDir + "/logger_test.go:86 lgr.TestLoggerWithDbg.func2) aaa\n", ""},
		{"DEBUG something 123 %s", []any{"aaa"},
			"2018/01/07 13:02:34.123 DEBUG (" + testDir + "/logger_test.go:86 lgr.TestLoggerWithDbg.func2) something 123 aaa\n", ""},
		{"[DEBUG] something 123 %s", []any{"aaa"},
			"2018/01/07 13:02:34.123 DEBUG (" + testDir + "/logger_test.go:86 lgr.TestLoggerWithDbg.func2) something 123 aaa\n", ""},
		{"INFO something 123 %s", []any{"aaa"},
			"2018/01/07 13:02:34.123 INFO  (" + testDir + "/logger_test.go:86 lgr.TestLoggerWithDbg.func2) something 123 aaa\n", ""},
		{"[INFO] something 123 %s", []any{"aaa"},
			"2018/01/07 13:02:34.123 INFO  (" + testDir + "/logger_test.go:86 lgr.TestLoggerWithDbg.func2) something 123 aaa\n", ""},
		{"blah something 123 %s", []any{"aaa"},
			"2018/01/07 13:02:34.123 INFO  (" + testDir + "/logger_test.go:86 lgr.TestLoggerWithDbg.func2) blah something 123 aaa\n", ""},
		{"WARN something 123 %s", []any{"aaa"},
			"2018/01/07 13:02:34.123 WARN  (" + testDir + "/logger_test.go:86 lgr.TestLoggerWithDbg.func2) something 123 aaa\n", ""},
		{"ERROR something 123 %s", []any{"aaa"},
			"2018/01/07 13:02:34.123 ERROR (" + testDir + "/logger_test.go:86 lgr.TestLoggerWithDbg.func2) something 123 aaa\n",
			"2018/01/07 13:02:34.123 ERROR (" + testDir + "/logger_test.go:86 lgr.TestLoggerWithDbg.func2) something 123 aaa\n"},
	}

	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Debug, Format(FullDebug), Out(rout), Err(rerr))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }
	for i, tt := range tbl {
		tt := tt
		rout.Reset()
		rerr.Reset()
		t.Run(fmt.Sprintf("check-%d", i), func(t *testing.T) {
			l.Logf(tt.format, tt.args...)
			assert.Equal(t, tt.rout, rout.String())
			assert.Equal(t, tt.rerr, rerr.String())
		})
	}

	l = New(Debug, Out(rout), Err(rerr), Format(WithMsec)) // no caller
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	rout.Reset()
	rerr.Reset()
	l.Logf("[DEBUG] something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34.000 DEBUG something 123 err\n", rout.String())
	assert.Empty(t, rerr.String())

	l = New(Debug, Out(rout), Err(rerr), Format(ShortDebug)) // caller file only
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	rout.Reset()
	rerr.Reset()
	l.Logf("[DEBUG] something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34.000 DEBUG ("+testDir+"/logger_test.go:104) something 123 err\n", rout.String())

	f := `{{.DT.Format "2006/01/02 15:04:05.000"}} {{.Level}} ({{.CallerFunc}}) {{.Message}}`
	l = New(Debug, Out(rout), Err(rerr), Format(f)) // caller func only
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	rout.Reset()
	rerr.Reset()
	l.Logf("[DEBUG] something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34.000 DEBUG (lgr.TestLoggerWithDbg) something 123 err\n", rout.String())
}

func TestLoggerWithPkg(t *testing.T) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Debug, Out(rout), Err(rerr), Format(WithPkg))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }
	l.Logf("[DEBUG] something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34.123 DEBUG ("+strings.Split(testDir, "@")[0]+") something 123 err\n", rout.String())
}

func TestLoggerWithCallerDepth(t *testing.T) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l1 := New(Debug, Out(rout), Err(rerr), Format(FullDebug), CallerDepth(1))
	l1.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }

	f := func(l L) {
		l.Logf("[DEBUG] something 123 %s", "err")
	}
	f(l1)

	assert.Equal(t, "2018/01/07 13:02:34.123 DEBUG ("+testDir+"/logger_test.go:132 lgr.TestLoggerWithCallerDepth) something 123 err\n",
		rout.String())

	rout.Reset()
	rerr.Reset()
	l2 := New(Debug, Out(rout), Err(rerr), Format(FullDebug), CallerDepth(0))
	l2.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }
	f(l2)
	assert.Equal(t, "2018/01/07 13:02:34.123 DEBUG ("+testDir+"/logger_test.go:130 lgr.TestLoggerWithCallerDepth."+
		"func2) something 123 err\n", rout.String())
}

// nolint dupl
func TestLogger_formatWithOptions(t *testing.T) {
	tbl := []struct {
		opts  []Option
		elems layout
		res   string
	}{
		{
			[]Option{},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "INFO "},
			"2018/01/07 13:02:34 INFO  blah blah",
		},
		{
			[]Option{Msec},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG"},
			"2018/01/07 13:02:34.000 DEBUG blah blah",
		},
		{
			[]Option{Msec, LevelBraces},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG"},
			"2018/01/07 13:02:34.000 [DEBUG] blah blah",
		},
		{
			[]Option{CallerFile, Msec},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG",
				CallerFile: "file1.go", CallerLine: 12},
			"2018/01/07 13:02:34.000 DEBUG {file1.go:12} blah blah",
		},
		{
			[]Option{CallerFunc, CallerPkg},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG",
				CallerFunc: "func1", CallerPkg: "pkg"},
			"2018/01/07 13:02:34 DEBUG {func1 pkg} blah blah",
		},
	}

	for n, tt := range tbl {
		tt := tt
		l := New(tt.opts...)
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			assert.Equal(t, tt.res, l.formatWithOptions(tt.elems))
		})
	}
}

// nolint dupl
func TestLogger_formatWithMapper(t *testing.T) {
	tbl := []struct {
		opts  []Option
		elems layout
		res   string
	}{
		{
			[]Option{},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "INFO "},
			"!TM=2018/01/07 13:02:34=TM! !IF=INFO =IF! !IF=blah blah*=IF!",
		},
		{
			[]Option{Msec},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG"},
			"!TM=2018/01/07 13:02:34.000=TM! !DG=DEBUG=DG! !DG=blah blah*=DG!",
		},
		{
			[]Option{Msec, LevelBraces},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG"},
			"!TM=2018/01/07 13:02:34.000=TM! !DG=[DEBUG]=DG! !DG=blah blah*=DG!",
		},
		{
			[]Option{CallerFile, Msec},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG",
				CallerFile: "file1.go", CallerLine: 12},
			"!TM=2018/01/07 13:02:34.000=TM! !DG=DEBUG=DG! !CL={file1.go:12}=CL! !DG=blah blah*=DG!",
		},
		{
			[]Option{CallerFunc, CallerPkg},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG",
				CallerFunc: "func1", CallerPkg: "pkg"},
			"!TM=2018/01/07 13:02:34=TM! !DG=DEBUG=DG! !CL={func1 pkg}=CL! !DG=blah blah*=DG!",
		},
	}

	mp := Mapper{
		MessageFunc: func(s string) string {
			return s + "*"
		},
		ErrorFunc: func(s string) string {
			return "!ER=" + s + "=ER!"
		},
		WarnFunc: func(s string) string {
			return "!WR=" + s + "=WR!"
		},
		InfoFunc: func(s string) string {
			return "!IF=" + s + "=IF!"
		},
		DebugFunc: func(s string) string {
			return "!DG=" + s + "=DG!"
		},
		CallerFunc: func(s string) string {
			return "!CL=" + s + "=CL!"
		},
		TimeFunc: func(s string) string {
			return "!TM=" + s + "=TM!"
		},
	}

	for n, tt := range tbl {
		tt := tt
		opts := []Option{}
		opts = append(opts, tt.opts...)
		opts = append(opts, Map(mp))
		l := New(opts...)
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			assert.Equal(t, tt.res, l.formatWithOptions(tt.elems))
		})
	}
}

// nolint dupl
func TestLogger_formatWithPartialMapper(t *testing.T) {
	tbl := []struct {
		opts  []Option
		elems layout
		res   string
	}{
		{
			[]Option{},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "INFO "},
			"!TM=2018/01/07 13:02:34=TM! INFO  blah blah*",
		},
		{
			[]Option{Msec},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG"},
			"!TM=2018/01/07 13:02:34.000=TM! DEBUG blah blah*",
		},
		{
			[]Option{Msec, LevelBraces},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG"},
			"!TM=2018/01/07 13:02:34.000=TM! [DEBUG] blah blah*",
		},
		{
			[]Option{CallerFile, Msec},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG",
				CallerFile: "file1.go", CallerLine: 12},
			"!TM=2018/01/07 13:02:34.000=TM! DEBUG {file1.go:12} blah blah*",
		},
		{
			[]Option{CallerFunc, CallerPkg},
			layout{DT: time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local), Message: "blah blah", Level: "DEBUG",
				CallerFunc: "func1", CallerPkg: "pkg"},
			"!TM=2018/01/07 13:02:34=TM! DEBUG {func1 pkg} blah blah*",
		},
	}

	mp := Mapper{
		MessageFunc: func(s string) string {
			return s + "*"
		},

		WarnFunc: func(s string) string {
			return "!WR=" + s + "=WR!"
		},

		TimeFunc: func(s string) string {
			return "!TM=" + s + "=TM!"
		},
	}

	for n, tt := range tbl {
		tt := tt
		opts := []Option{}
		opts = append(opts, tt.opts...)
		opts = append(opts, Map(mp))
		l := New(opts...)
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			assert.Equal(t, tt.res, l.formatWithOptions(tt.elems))
		})
	}
}

func TestLoggerWithPanic(t *testing.T) {
	fatalCalls := 0
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Debug, Format(FuncDebug), Out(rout), Err(rerr))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	l.fatal = func() { fatalCalls++ }

	l.Logf("PANIC oh my, panic now! %v", errors.New("bad thing happened"))
	assert.Equal(t, 1, fatalCalls)
	assert.Equal(t, "2018/01/07 13:02:34.000 PANIC (lgr.TestLoggerWithPanic) oh my, panic now! bad thing happened\n", rout.String())

	t.Log(rerr.String()) //nolint:govet
	assert.True(t, strings.HasPrefix(rerr.String(), "2018/01/07 13:02:34.000 PANIC"))
	assert.Contains(t, rerr.String(), "github.com/go-pkgz/lgr.getDump")
	assert.Contains(t, rerr.String(), "/"+testDir+"/logger.go:")

	rout.Reset()
	rerr.Reset()
	l.Logf("[FATAL] oh my, fatal error! %v", errors.New("bad thing happened"))
	assert.Equal(t, 2, fatalCalls)
	assert.Equal(t, "2018/01/07 13:02:34.000 FATAL (lgr.TestLoggerWithPanic) oh my, fatal error! bad thing happened\n", rout.String())
	assert.Equal(t, "2018/01/07 13:02:34.000 FATAL (lgr.TestLoggerWithPanic) oh my, fatal error! bad thing happened\n", rerr.String())

	rout.Reset()
	rerr.Reset()
	fatalCalls = 0
	l = New(Out(rout), Err(rerr))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	l.fatal = func() { fatalCalls++ }
	l.Logf("[PANIC] oh my, panic now! %v", errors.New("bad thing happened"))
	assert.Equal(t, 1, fatalCalls)
	assert.Equal(t, "2018/01/07 13:02:34 PANIC oh my, panic now! bad thing happened\n", rout.String())
	assert.True(t, strings.HasPrefix(rerr.String(), "2018/01/07 13:02:34 PANIC"))
	assert.Contains(t, rerr.String(), "github.com/go-pkgz/lgr.getDump")
	assert.Contains(t, rerr.String(), "/"+testDir+"/logger.go:")
}

func TestLoggerErrorWithDump(t *testing.T) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Debug, Format(FuncDebug), Out(rout), Err(rerr), StackTraceOnError)
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	l.Logf("ERROR oh my, error now! %v", errors.New("bad thing happened"))
	lines := strings.Split(rout.String(), "\n")
	assert.Equal(t, "2018/01/07 13:02:34.000 ERROR (lgr.TestLoggerErrorWithDump) oh my, error now! bad thing happened", lines[0])
	assert.Equal(t, ">>> stack trace:", lines[1])
	assert.Contains(t, lines[2], "github.com/go-pkgz/lgr.TestLoggerErrorWithDump(")
	assert.Contains(t, lines[3], testDir+"/logger_test.go:366")
}

func TestLoggerWithErrorSameOutputs(t *testing.T) {
	fatalCalls := 0
	rout := bytes.NewBuffer([]byte{})
	l := New(Debug, Format(FuncDebug), Out(rout), Err(rout))
	l.fatal = func() { fatalCalls++ }
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }

	l.Logf("ERROR oh my, error now! %v", errors.New("bad thing happened"))
	assert.Equal(t, "2018/01/07 13:02:34.000 ERROR (lgr.TestLoggerWithErrorSameOutputs) oh my, error now! bad thing happened\n", rout.String())

	rout.Reset()
	l.Logf("FATAL oh my, error now! %v", errors.New("bad thing happened"))
	assert.Equal(t, "2018/01/07 13:02:34.000 FATAL (lgr.TestLoggerWithErrorSameOutputs) oh my, error now! bad thing happened\n", rout.String())
	assert.Equal(t, 1, fatalCalls)
}

func TestLoggerConcurrent(t *testing.T) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Debug, Out(rout), Err(rerr))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }

	var wg sync.WaitGroup
	wg.Add(1000)
	for i := 0; i < 1000; i++ {
		go func(i int) {
			l.Logf("[DEBUG] test test 123 debug message #%d, %v", i, errors.New("some error"))
			wg.Done()
		}(i)
	}
	wg.Wait()

	assert.Len(t, strings.Split(rout.String(), "\n"), 1001)
	assert.Empty(t, rerr.String())
}

func TestLoggerWithLevelBraces(t *testing.T) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Debug, Out(rout), Err(rerr), Format(`{{.DT.Format "2006/01/02 15:04:05"}} [{{.Level}}] {{.Message}}`))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }
	l.Logf("[INFO] something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34 [INFO]  something 123 err\n", rout.String())

	l = New(Debug, Out(rout), Err(rerr), LevelBraces)
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }
	rout.Reset()
	rerr.Reset()
	l.Logf("[ERROR] some warning 123")
	assert.Equal(t, "2018/01/07 13:02:34 [ERROR] some warning 123\n", rout.String())
	assert.Equal(t, "2018/01/07 13:02:34 [ERROR] some warning 123\n", rerr.String())

	rout.Reset()
	rerr.Reset()
	l.Logf("WARN some warning 123")
	assert.Equal(t, "2018/01/07 13:02:34 [WARN]  some warning 123\n", rout.String())
}

func TestLoggerWithLevelBraces_KeepsTagsInMessage(t *testing.T) {
	tbl := []struct{ msg, want string }{
		{"INFO got [WARN ] tag", "2018/01/07 13:02:34 [INFO]  got [WARN ] tag\n"},
		{"WARN got [INFO ] tag", "2018/01/07 13:02:34 [WARN]  got [INFO ] tag\n"},
		{"WARN got [WARN ] tag", "2018/01/07 13:02:34 [WARN]  got [WARN ] tag\n"},
		{"ERROR got [INFO ] and [WARN ] tags", "2018/01/07 13:02:34 [ERROR] got [INFO ] and [WARN ] tags\n"},
	}
	for _, tt := range tbl {
		t.Run(tt.msg, func(t *testing.T) {
			out := bytes.Buffer{}
			l := New(Out(&out), Err(&out), LevelBraces)
			l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
			l.Logf(tt.msg)
			assert.Equal(t, tt.want, out.String())
		})
	}
}

func TestLoggerWithTrace(t *testing.T) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Trace, Out(rout), Err(rerr))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }

	l.Logf("[INFO] something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  something 123 err\n", rout.String())

	rout.Reset()
	rerr.Reset()
	l.Logf("[DEBUG] something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34 DEBUG something 123 err\n", rout.String())

	rout.Reset()
	rerr.Reset()
	l.Logf("[TRACE] something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34 TRACE something 123 err\n", rout.String())

	l = New(Debug, Out(rout), Err(rerr))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }
	rout.Reset()
	rerr.Reset()
	l.Logf("[TRACE] something 123 %s", "err")
	assert.Empty(t, rout.String())

	l = New(Trace, Out(rout), Err(rerr), CallerPkg)
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }
	rout.Reset()
	rerr.Reset()
	l.Logf("[TRACE] something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34 TRACE {"+strings.Split(testDir, "@")[0]+"} something 123 err\n", rout.String())
}

func TestLoggerWithInvalidTemplate(t *testing.T) {

	// invalid template format
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Out(rout), Err(rerr), Format(`{{.DT.Format "2006/01/02 15:04:05"}} {{{.BadThing}} {{.Message}}`))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }
	l.Logf("[INFO] something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  something 123 err\n", rout.String(), "default format")

	// invalid var
	rout, rerr = bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l1 := New(Out(rout), Err(rerr), Format(`{{.DT.Format "2006/01/02 15:04:05"}} {{.BadThing}} {{.Message}}`))
	l1.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }
	l1.Logf("[INFO] something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  something 123 err\n", rout.String(), "default format")
}

func TestLoggerOverwriteFormat(t *testing.T) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Debug, Out(rout), Err(rerr), Msec, Format(Short), CallerFile) // mix Format with individual flags
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }
	l.Logf("INFO something 123 %s", "err")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  something 123 err\n", rout.String(), "short format enforced")
}

func TestLoggerNoSpaceLevel(t *testing.T) {
	tbl := []struct {
		format     string
		args       []any
		rout, rerr string
	}{
		{"INFOsomething 123 %s", []any{"aaa1"}, "2018/01/07 13:02:34.000 INFO  INFOsomething 123 aaa1\n", ""},
		{"[INFO]something 123 %s", []any{"aaa1"}, "2018/01/07 13:02:34.000 INFO  something 123 aaa1\n", ""},
		{"[INFO]something 123 %s", []any{"aaa1\n"}, "2018/01/07 13:02:34.000 INFO  something 123 aaa1\n", ""},
		{"[WARN]something 123 %s", []any{"aaa1"}, "2018/01/07 13:02:34.000 WARN  something 123 aaa1\n", ""},
		{"[ERROR]something 123 %s", []any{"aaa1"}, "2018/01/07 13:02:34.000 ERROR something 123 aaa1\n",
			"2018/01/07 13:02:34.000 ERROR something 123 aaa1\n"},
		{"WARNsomething 123 %s", []any{"aaa1"}, "2018/01/07 13:02:34.000 INFO  WARNsomething 123 aaa1\n", ""},
		{"ERRORsomething 123 %s", []any{"aaa1"}, "2018/01/07 13:02:34.000 INFO  ERRORsomething 123 aaa1\n", ""},
	}
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Out(rout), Err(rerr), Msec)
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	for i, tt := range tbl {
		tt := tt
		rout.Reset()
		rerr.Reset()
		t.Run(fmt.Sprintf("check-%d", i), func(t *testing.T) {
			l.Logf(tt.format, tt.args...)
			assert.Equal(t, tt.rout, rout.String())
			assert.Equal(t, tt.rerr, rerr.String())
		})
	}
}

func TestLoggerHidden(t *testing.T) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Out(rout), Err(rerr), Format(Short), Secret("password", "secret", "", " "))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 123000000, time.Local) }
	l.Logf("INFO something password 123 secret xyz")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  something ****** 123 ****** xyz\n", rout.String(), "secrets secrets")
}

func TestIsStreamsSame(t *testing.T) {
	{ // with stdout and stderr
		sout, serr := os.Stdout, os.Stderr
		assert.True(t, isStreamsSame(sout, serr))
	}
	{ // with same file
		dir := t.TempDir()
		f, err := os.CreateTemp(dir, "test")
		require.NoError(t, err)
		defer os.Remove(f.Name())
		assert.True(t, isStreamsSame(f, f))
	}
	{ // with different files
		dir := t.TempDir()
		f1, err := os.CreateTemp(dir, "test")
		require.NoError(t, err)
		defer os.Remove(f1.Name())
		f2, err := os.CreateTemp(dir, "test")
		require.NoError(t, err)
		defer os.Remove(f2.Name())
		assert.False(t, isStreamsSame(f1, f2))
	}
	{ // with same buffer
		buf := bytes.NewBuffer([]byte{})
		assert.True(t, isStreamsSame(buf, buf))
	}
	{ // with different buffers
		buf1, buf2 := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
		sout, serr := buf1, buf2
		assert.False(t, isStreamsSame(sout, serr))
	}
	{ // with a writer func, which can't be compared
		w := writerFunc(func(p []byte) (int, error) { return len(p), nil })
		assert.False(t, isStreamsSame(w, w))
	}
	{ // with a comparable struct holding a writer func
		w := wrappedWriter{w: writerFunc(func(p []byte) (int, error) { return len(p), nil })}
		assert.False(t, isStreamsSame(w, w))
	}
	{ // with a struct writer holding a nil interface, which can be compared
		w := taggedWriter{w: &bytes.Buffer{}}
		require.Nil(t, w.tag)
		assert.True(t, isStreamsSame(w, w))
	}
	{ // with a struct writer holding an empty array of a type that can't be compared
		w := wrappedWriter{w: emptyArrayWriter{}}
		assert.False(t, isStreamsSame(w, w))
	}
}

func TestNewWithWriterFuncs(t *testing.T) {
	var out, errOut bytes.Buffer
	l := New(Out(writerFunc(out.Write)), Err(writerFunc(errOut.Write)), Msec)
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	l.Logf("ERROR something")
	assert.Equal(t, "2018/01/07 13:02:34.000 ERROR something\n", out.String())
	assert.Equal(t, "2018/01/07 13:02:34.000 ERROR something\n", errOut.String())
}

// writerFunc is an io.Writer made of a func, a type that can't be compared
type writerFunc func(p []byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// wrappedWriter is a comparable type, but comparing two of them panics when the writer inside is a func
type wrappedWriter struct {
	w interface{ Write(p []byte) (int, error) }
}

func (w wrappedWriter) Write(p []byte) (int, error) { return w.w.Write(p) }

// taggedWriter is a comparable writer type with an interface field left nil
type taggedWriter struct {
	w   interface{ Write(p []byte) (int, error) }
	tag any
}

func (w taggedWriter) Write(p []byte) (int, error) { return w.w.Write(p) }

// emptyArrayWriter has a field of a type that can't be compared, even with no elements
type emptyArrayWriter struct{ _ [0]func() }

func (emptyArrayWriter) Write(p []byte) (int, error) { return len(p), nil }

func TestFormatOverridesLevelBraces(t *testing.T) {
	var out bytes.Buffer
	for _, logger := range []*Logger{
		New(Out(&out), LevelBraces, Format("{{.Message}}")),
		New(Out(&out), Format("{{.Message}}"), LevelBraces),
	} {
		out.Reset()
		logger.Logf("INFO copied [INFO ] and [WARN ] tags")
		assert.Equal(t, "copied [INFO ] and [WARN ] tags\n", out.String())
	}
}

func TestLoggerFormatSpacing(t *testing.T) {
	tbl := []struct{ format, msg, want string }{
		{`{{.Level}} {{.CallerLine}} {{.Message}}`, "WARN test", "WARN  LINE test\n"},
		{`{{ .Level }} {{ .CallerLine }} {{ .Message }}`, "WARN test", "WARN  LINE test\n"},
		{`{{.Level}} {{printf "%d" .CallerLine}} {{.Message}}`, "WARN test", "WARN  LINE test\n"},
		{`{{.Level}} {{- /* no space */ -}} {{- .CallerLine}} {{.Message}}`, "WARN test", "WARN LINE test\n"},
		{`[{{.Level}}] {{.Message}}`, "WARN test", "[WARN]  test\n"},
		{`[{{ .Level }}] {{ .Message }}`, "WARN test", "[WARN]  test\n"},
		{`[{{- .Level -}}] {{.Message}}`, "WARN test", "[WARN]  test\n"},
		{`[ {{.Level}} ] {{.Message}}`, "WARN [INFO ] test", "[ WARN  ] [INFO ] test\n"},
		{`[{{.Level}}] {{.Message}}`, "WARN got [INFO ] tag", "[WARN]  got [INFO ] tag\n"},
	}
	for _, tt := range tbl {
		t.Run(tt.format, func(t *testing.T) {
			out := bytes.Buffer{}
			l := New(Out(&out), Err(&out), Format(tt.format))
			_, _, line, _ := runtime.Caller(0)
			l.Logf(tt.msg)
			assert.Equal(t, strings.ReplaceAll(tt.want, "LINE", strconv.Itoa(line+1)), out.String())
		})
	}
}

func BenchmarkNoDbgNoFormat(b *testing.B) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Out(rout), Err(rerr))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }

	e := errors.New("some error")
	for n := 0; n < b.N; n++ {
		l.Logf("[INFO] test test 123 debug message #%d, %v", n, e)
	}
}

func BenchmarkNoDbgFormat(b *testing.B) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Out(rout), Err(rerr), Format(Short))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }

	e := errors.New("some error")
	for n := 0; n < b.N; n++ {
		l.Logf("[INFO] test test 123 debug message #%d, %v", n, e)
	}
}

func BenchmarkWithDbgNoFormat(b *testing.B) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Debug, Out(rout), Err(rerr), CallerFile, CallerFunc, CallerPkg)
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }

	e := errors.New("some error")
	for n := 0; n < b.N; n++ {
		l.Logf("INFO test test 123 debug message #%d, %v", n, e)
	}
}

func BenchmarkWithDbgAndFormat(b *testing.B) {
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Debug, Format(FullDebug), Out(rout), Err(rerr))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }

	e := errors.New("some error")
	for n := 0; n < b.N; n++ {
		l.Logf("INFO test test 123 debug message #%d, %v", n, e)
	}
}

var testDir = func() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("can't get caller info")
	}
	return path.Base(path.Dir(file))
}()

func TestLogger_SecretsLongestFirst(t *testing.T) {
	rout := bytes.NewBuffer([]byte{})
	l := New(Out(rout), Err(rout), Format(Short), Secret("abc", "abcdef"))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	l.Logf("INFO token abcdef and abc")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  token ****** and ******\n", rout.String())
}

func TestLogger_AddRemoveSecrets(t *testing.T) {
	rout := bytes.NewBuffer([]byte{})
	l := New(Out(rout), Err(rout), Format(Short), Secret("password"))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }

	l.Logf("INFO password token1 token2")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  ****** token1 token2\n", rout.String())

	rout.Reset()
	l.AddSecrets("token1", "token2", "", " ")
	l.AddSecrets("token1")
	l.Logf("INFO password token1 token2")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  ****** ****** ******\n", rout.String())

	rout.Reset()
	l.RemoveSecrets("token1", "password")
	l.Logf("INFO password token1 token2")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  password token1 ******\n", rout.String())
}

func TestLogger_SecretsReadOncePerLine(t *testing.T) {
	rout := bytes.NewBuffer([]byte{})
	var l *Logger
	removeAndLeak := func(s string) string {
		l.RemoveSecrets("token1")
		return s + " token1"
	}
	l = New(Out(rout), Err(rout), Secret("token1"), Map(Mapper{MessageFunc: removeAndLeak}))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }

	l.Logf("INFO first")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  first ******\n", rout.String(), "secret removed mid-line is still hidden in that line")

	rout.Reset()
	l.Logf("INFO second")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  second token1\n", rout.String())
}

func TestLogger_NewIgnoresPackageSecrets(t *testing.T) {
	AddSecrets("pkg-secret")
	defer RemoveSecrets("pkg-secret")

	rout := bytes.NewBuffer([]byte{})
	l := New(Out(rout), Err(rout), Format(Short))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	l.Logf("INFO with pkg-secret")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  with pkg-secret\n", rout.String())
}

func TestLogger_SecretsChangedWhileLogging(t *testing.T) {
	rout := &syncBuffer{}
	l := New(Out(rout), Err(rout), Format(Short), Secret("initial"))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 500; j++ {
				l.Logf("INFO initial kept dropped %d", j)
			}
		}()
	}
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				v := "tmp-" + strconv.Itoa(i) + "-" + strconv.Itoa(j)
				l.AddSecrets(v, "kept", "dropped")
				l.RemoveSecrets(v)
			}
		}(i)
	}
	wg.Wait()
	assert.NotContains(t, rout.String(), "initial")

	l.RemoveSecrets("dropped")
	rout.Reset()
	l.Logf("INFO initial kept dropped tmp-0-0")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  ****** ****** dropped tmp-0-0\n", rout.String())
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *syncBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf.Reset()
}

func TestLogger_MapperWithNilFuncs(t *testing.T) {
	tbl := []struct {
		name   string
		mapper Mapper
		want   string
	}{
		{name: "message func only", mapper: Mapper{MessageFunc: strings.ToUpper}, want: "2018/01/07 13:02:34 INFO  SOMETHING 123\n"},
		{name: "zero mapper", mapper: Mapper{}, want: "2018/01/07 13:02:34 INFO  something 123\n"},
	}
	for _, tt := range tbl {
		t.Run(tt.name, func(t *testing.T) {
			rout := bytes.NewBuffer([]byte{})
			l := New(Out(rout), Err(rout), Map(tt.mapper))
			l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
			require.NotPanics(t, func() { l.Logf("INFO something 123") })
			assert.Equal(t, tt.want, rout.String())
		})
	}
}

func TestLogger_MappedLevelsAndMissingCaller(t *testing.T) {
	mapper := Mapper{
		TimeFunc:  func(string) string { return "time" },
		WarnFunc:  func(s string) string { return "warn(" + s + ")" },
		DebugFunc: func(s string) string { return "debug(" + s + ")" },
		ErrorFunc: func(s string) string { return "error(" + s + ")" },
	}
	tbl := []struct {
		name  string
		level string
		opts  []Option
		want  string
	}{
		{"padded warning", "WARN ", []Option{LevelBraces}, "time warn([WARN ]) warn(msg)"},
		{"trace", "TRACE", nil, "time debug(TRACE) debug(msg)"},
		{"error", "ERROR", nil, "time error(ERROR) error(msg)"},
		{"panic", "PANIC", nil, "time error(PANIC) error(msg)"},
		{"fatal", "FATAL", nil, "time error(FATAL) error(msg)"},
		{"missing function and package", "INFO ", []Option{CallerFunc, CallerPkg}, "time INFO  {} msg"},
		{"missing file", "INFO ", []Option{CallerFile, CallerFunc, CallerPkg}, "time INFO  {:0} msg"},
	}
	for _, tt := range tbl {
		t.Run(tt.name, func(t *testing.T) {
			l := New(append(tt.opts, Map(mapper))...)
			assert.Equal(t, tt.want, l.formatWithOptions(layout{Level: tt.level, Message: "msg"}))
		})
	}
}

func TestLogger_TraceRegexDropsLoggerFrames(t *testing.T) {
	caller := "main.doWork(...)\n\t/app/main.go:16\nmain.main()\n\t/app/main.go:12 +0xe0\n"
	printf := "github.com/go-pkgz/lgr.Printf(...)\n\t/src/lgr/interface.go:31\n"
	tbl := []struct {
		name  string
		stack string
		want  string
	}{
		{name: "module cache", want: caller, stack: "goroutine 1 [running]:\n" +
			"github.com/go-pkgz/lgr.(*Logger).logf(0x1, {0x2?, 0x3?}, {0x4?, 0x5?, 0x6?})\n" +
			"\t/home/user/go/pkg/mod/github.com/go-pkgz/lgr@v0.12.4/logger.go:238 +0x944\n" +
			"github.com/go-pkgz/lgr.(*Logger).Logf(...)\n" +
			"\t/home/user/go/pkg/mod/github.com/go-pkgz/lgr@v0.12.4/logger.go:147\n" + caller},
		{name: "vendored with prefix", want: caller, stack: "goroutine 1 [running]:\n" +
			"app/vendor/github.com/go-pkgz/lgr.(*Logger).logf(0x1, {0x2, 0x3}, {0x4, 0x5, 0x6})\n" +
			"\t/app/vendor/github.com/go-pkgz/lgr/logger.go:238 +0x944\n" +
			"app/vendor/github.com/go-pkgz/lgr.(*Logger).Logf(...)\n" +
			"\t/app/vendor/github.com/go-pkgz/lgr/logger.go:147\n" + caller},
		{name: "renamed checkout", want: caller, stack: "goroutine 1 [running]:\n" +
			"github.com/go-pkgz/lgr.(*Logger).logf(0x1, {0x2, 0x3}, {0x4, 0x5, 0x6})\n" +
			"\t/src/some-other-name/logger.go:238 +0x944\n" + caller},
		{name: "package Printf frame is kept", want: printf + caller, stack: "goroutine 1 [running]:\n" +
			"github.com/go-pkgz/lgr.(*Logger).logf(0x1, {0x2, 0x3}, {0x4, 0x5, 0x6})\n" +
			"\t/src/lgr/logger.go:238 +0x944\n" + printf + caller},
	}
	for _, tt := range tbl {
		t.Run(tt.name, func(t *testing.T) {
			parts := reTraceDefault.Split(tt.stack, -1)
			assert.Equal(t, tt.want, parts[len(parts)-1])
		})
	}
}

func TestExtractLevelPrefixes(t *testing.T) {
	tbl := []struct {
		line, level, msg string
		found            bool
	}{
		{"WARN disk almost full", "WARN", " disk almost full", true},
		{"WARN: disk almost full", "WARN", ": disk almost full", true},
		{"WARN\tdisk almost full", "WARN", "\tdisk almost full", true},
		{"WARN", "WARN", "", true},
		{"[WARN]disk almost full", "WARN", "disk almost full", true},
		{"[WARN] disk almost full\n", "WARN", " disk almost full\n", true},
		{"WARNING: disk almost full", "INFO", "WARNING: disk almost full", false},
		{"DEBUGGING started", "INFO", "DEBUGGING started", false},
		{"TRACEROUTE done", "INFO", "TRACEROUTE done", false},
		{"ERRORS: 3", "INFO", "ERRORS: 3", false},
		{"FATALITY count is 3", "INFO", "FATALITY count is 3", false},
		{"PANICKED users: 0", "INFO", "PANICKED users: 0", false},
		{"no prefix", "INFO", "no prefix", false},
	}
	for _, tt := range tbl {
		t.Run(tt.line, func(t *testing.T) {
			level, msg, found := extractLevel(tt.line)
			assert.Equal(t, tt.level, level)
			assert.Equal(t, tt.msg, msg)
			assert.Equal(t, tt.found, found)
		})
	}
}

func TestLoggerLevelNeedsBoundary(t *testing.T) {
	fatalCalls := 0
	rout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Out(rout), Err(rerr))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	l.fatal = func() { fatalCalls++ }

	l.Logf("FATALITY count is 3")
	l.Logf("PANICKED users: 0")
	l.Logf("ERRORS: 3")
	l.Logf("DEBUGGING started")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  FATALITY count is 3\n2018/01/07 13:02:34 INFO  PANICKED users: 0\n"+
		"2018/01/07 13:02:34 INFO  ERRORS: 3\n2018/01/07 13:02:34 INFO  DEBUGGING started\n", rout.String())
	assert.Empty(t, rerr.String())
	assert.Equal(t, 0, fatalCalls)
}

func TestLoggerSlogHandlerLevel(t *testing.T) {
	fatalCalls := 0
	hout, rerr := bytes.NewBuffer([]byte{}), bytes.NewBuffer([]byte{})
	l := New(Err(rerr), Debug, SlogHandler(slog.NewTextHandler(hout, nil)))
	l.fatal = func() { fatalCalls++ }

	l.Logf("DEBUG below the handler level")
	l.Logf("INFO at the handler level")
	assert.NotContains(t, hout.String(), "below the handler level")
	assert.Contains(t, hout.String(), `level=INFO msg="at the handler level"`)

	hout.Reset()
	l = New(Err(rerr), SlogHandler(slog.NewTextHandler(hout, &slog.HandlerOptions{Level: slog.LevelError + 4})))
	l.fatal = func() { fatalCalls++ }
	l.Logf("FATAL not taken by the handler")
	assert.Equal(t, 1, fatalCalls, "FATAL exits whether the handler takes the record or not")
	l.Logf("PANIC not taken by the handler")
	assert.Equal(t, 2, fatalCalls, "PANIC exits whether the handler takes the record or not")
	assert.Contains(t, rerr.String(), "*** PANIC: not taken by the handler")
	assert.Empty(t, hout.String())
}

func TestLoggerHidesSecretEndingInNewlineAfterPrefix(t *testing.T) {
	pem := "-----BEGIN KEY-----\nabc\n-----END KEY-----\n"
	tbl := []struct {
		name string
		opts func(out *bytes.Buffer) []Option
	}{
		{"SlogHandler", func(out *bytes.Buffer) []Option { return []Option{SlogHandler(slog.NewTextHandler(out, nil))} }},
		{"Format", func(*bytes.Buffer) []Option { return []Option{Format(`{{.Level}} {{.Message}} end`)} }},
		{"Map", func(*bytes.Buffer) []Option {
			return []Option{Map(Mapper{MessageFunc: func(s string) string { return "<" + s + ">" }})}
		}},
	}
	for _, tt := range tbl {
		t.Run(tt.name, func(t *testing.T) {
			rout := bytes.NewBuffer([]byte{})
			l := New(append(tt.opts(rout), Out(rout), Secret(pem))...)
			l.Logf("[WARN] %s", pem)
			assert.Contains(t, rout.String(), "******")
			assert.NotContains(t, rout.String(), "abc")
		})
	}
}

func TestLoggerKeepsLineEndFromSecrets(t *testing.T) {
	rout := bytes.NewBuffer([]byte{})
	l := New(Out(rout), Secret("abc\n"))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	l.Logf("INFO xabc")
	l.Logf("INFO next")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  x******\n2018/01/07 13:02:34 INFO  next\n", rout.String())

	rout.Reset()
	pem := "-----BEGIN KEY-----\nabc\n-----END KEY-----\n"
	l = New(Out(rout), Secret(pem))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	l.Logf("WARN loaded %s", pem)
	l.Logf("INFO next")
	assert.Equal(t, "2018/01/07 13:02:34 WARN  loaded ******\n2018/01/07 13:02:34 INFO  next\n", rout.String())

	rout.Reset()
	l = New(Out(rout), Secret(pem))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	l.Logf("INFO key: %s", strings.TrimSpace(pem))
	l.Logf("INFO next")
	assert.Equal(t, "2018/01/07 13:02:34 INFO  key: ******\n2018/01/07 13:02:34 INFO  next\n", rout.String())

	rout.Reset()
	rerr := bytes.NewBuffer([]byte{})
	secret := "ERROR private-token\n"
	l = New(Out(rout), Err(rerr), Secret(secret))
	l.now = func() time.Time { return time.Date(2018, 1, 7, 13, 2, 34, 0, time.Local) }
	l.Logf("%s", secret)
	l.Logf("INFO next")
	assert.Equal(t, "2018/01/07 13:02:34 ******\n2018/01/07 13:02:34 INFO  next\n", rout.String())
	assert.Equal(t, "2018/01/07 13:02:34 ******\n", rerr.String(), "ERROR still goes to the err writer")
}

func callerLine() int {
	_, _, line, _ := runtime.Caller(1)
	return line
}

func TestLogger_UsableAfterWriterPanics(t *testing.T) {
	calls := 0
	l := New(Out(writerFunc(func(p []byte) (int, error) {
		calls++
		if calls == 1 {
			panic("writer failed")
		}
		return len(p), nil
	})))
	require.Panics(t, func() { l.Logf("INFO first") })
	require.True(t, l.lock.TryLock(), "the lock is released")
	l.lock.Unlock()
	l.Logf("INFO second")
	assert.Equal(t, 2, calls)
}
