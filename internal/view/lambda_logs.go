package view

import (
	"context"
	"fmt"

	"github.com/atotto/clipboard"
	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/derailed/tview"
	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/ui"
)

// LambdaLogs displays recent CloudWatch logs for a Lambda function.
type LambdaLogs struct {
	*tview.TextView

	app          *App
	actions      ui.KeyActions
	functionName string
}

// NewLambdaLogs returns a new Lambda logs viewer.
func NewLambdaLogs(app *App, functionName string) *LambdaLogs {
	return &LambdaLogs{
		TextView:     tview.NewTextView(),
		app:          app,
		actions:      make(ui.KeyActions),
		functionName: functionName,
	}
}

// Init initializes the component.
func (l *LambdaLogs) Init(_ context.Context) error {
	l.SetScrollable(true).SetWrap(true)
	l.SetDynamicColors(true)
	l.SetBorder(true)
	l.SetBorderPadding(0, 0, 1, 1)
	l.SetTitle(fmt.Sprintf("[aqua::b] Logs(%s) ", l.functionName))
	l.SetTitleColor(tcell.ColorAqua)
	l.SetInputCapture(l.keyboard)
	l.bindKeys()
	l.load()
	return nil
}

func (l *LambdaLogs) load() {
	cfg, ok := l.app.GetContext().Value(internal.KeySession).(awsV2.Config)
	if !ok {
		l.SetText("[red::b]No active AWS session.")
		return
	}
	logs, err := aws.GetLambdaLogs(cfg, l.functionName)
	if err != nil {
		l.SetText(fmt.Sprintf("[red::b]Error fetching logs:[-:-:-]\n%s", tview.Escape(err.Error())))
		return
	}
	if logs == "" {
		l.SetText("[yellow::b]No log events in the last 3 hours.")
		return
	}
	l.SetText(tview.Escape(logs))
	l.ScrollToEnd()
}

func (l *LambdaLogs) bindKeys() {
	l.actions.Set(ui.KeyActions{
		tcell.KeyEscape: ui.NewKeyAction("Back", l.app.PrevCmd, true),
		ui.KeyR:         ui.NewKeyAction("Refresh", l.refreshCmd, true),
		ui.KeyC:         ui.NewKeyAction("Copy", l.copyCmd, true),
	})
}

func (l *LambdaLogs) keyboard(evt *tcell.EventKey) *tcell.EventKey {
	if a, ok := l.actions[ui.AsKey(evt)]; ok {
		return a.Action(evt)
	}
	return evt
}

func (l *LambdaLogs) refreshCmd(evt *tcell.EventKey) *tcell.EventKey {
	l.load()
	l.app.Flash().Info("Logs refreshed")
	return nil
}

func (l *LambdaLogs) copyCmd(evt *tcell.EventKey) *tcell.EventKey {
	clipboard.WriteAll(l.GetText(true))
	l.app.Flash().Info("Logs copied to clipboard")
	return nil
}

// Name returns the component name.
func (l *LambdaLogs) Name() string { return "logs" }

// Start runs the component.
func (l *LambdaLogs) Start() {}

// Stop terminates the component.
func (l *LambdaLogs) Stop() {}

// Hints returns menu hints.
func (l *LambdaLogs) Hints() model.MenuHints { return l.actions.Hints() }
