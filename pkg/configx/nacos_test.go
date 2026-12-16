package configx

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"github.com/go-kratos/kratos/v3/config"
)

type emptyRemoteSource struct{}

func (emptyRemoteSource) Load() ([]*config.KeyValue, error) {
	return []*config.KeyValue{{Key: "bff-dynamic.yaml", Value: []byte(""), Format: "yaml"}}, nil
}

func (emptyRemoteSource) Watch() (config.Watcher, error) {
	ctx, cancel := context.WithCancel(context.Background())
	return &passiveWatcher{ctx: ctx, cancel: cancel}, nil
}

func TestDynamicHolderSurvivesEmptyRemoteNacos(t *testing.T) {
	type sampleCfg struct {
		MaintenanceMode bool   `json:"maintenance_mode"`
		AllowRegister   bool   `json:"allow_register"`
		LogLevel        string `json:"log_level"`
	}

	def := sampleCfg{
		MaintenanceMode: false,
		AllowRegister:   true,
		LogLevel:        "info",
	}

	c := config.New(config.WithSource(
		NewDefaultSource("dynamic", def),
		emptyRemoteSource{},
	))
	defer c.Close()

	if err := c.Load(); err != nil {
		t.Fatalf("expected Load with empty remote source to succeed, got %v", err)
	}

	called := false
	holder, err := NewDynamicHolder(c, "dynamic", def, slog.New(slog.NewTextHandler(os.Stdout, nil)), func(v sampleCfg) {
		called = true
		if !v.AllowRegister || v.LogLevel != "info" {
			t.Fatalf("unexpected default callback value: %+v", v)
		}
	})
	if err != nil {
		t.Fatalf("expected NewDynamicHolder to succeed without key not found, got %v", err)
	}
	if !called || !holder.Get().AllowRegister {
		t.Fatalf("expected default value active and onChange invoked")
	}
}
