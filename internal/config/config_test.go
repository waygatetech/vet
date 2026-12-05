package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name         string
		contents     *string // nil means the file does not exist
		explicit     bool
		want         slog.Level
		wantCmd      []string // nil means the default
		wantReviewer []string // first reviewer's command; nil means the default
		wantOff      bool     // ReviewOn() is false
		wantErr      bool
	}{
		{name: "missing default file", want: slog.LevelInfo},
		{name: "review enabled", contents: ptr("review_enabled: true\n")},
		{name: "review disabled", contents: ptr("review_enabled: false\n"), wantOff: true},
		{name: "bad review enabled", contents: ptr("review_enabled: maybe\n"), wantErr: true},
		{name: "critic command", contents: ptr("critic_command: [codex, exec]\n"), wantCmd: []string{"codex", "exec"}},
		{name: "reviewers", contents: ptr("reviewers:\n  - {name: codex, command: [codex, exec], when: {min_tier: 2}}\n"), wantReviewer: []string{"codex", "exec"}},
		{name: "reviewer without name", contents: ptr("reviewers:\n  - {command: [codex]}\n"), wantErr: true},
		{name: "reviewer without command", contents: ptr("reviewers:\n  - {name: codex}\n"), wantErr: true},
		{name: "duplicate reviewer", contents: ptr("reviewers:\n  - {name: a, command: [x]}\n  - {name: a, command: [y]}\n"), wantErr: true},
		{name: "unknown trigger", contents: ptr("reviewers:\n  - {name: a, command: [x], when: {tier: 2}}\n"), wantErr: true},
		{name: "empty when", contents: ptr("reviewers:\n  - {name: a, command: [x], when: {}}\n"), wantErr: true},
		{name: "bad path glob", contents: ptr("reviewers:\n  - {name: a, command: [x], when: {paths: [\"[\"]}}\n"), wantErr: true},
		{name: "removed reviewer_command", contents: ptr("reviewer_command: [codex, exec]\n"), wantErr: true},
		{name: "missing explicit file", explicit: true, wantErr: true},
		{name: "empty file", contents: ptr(""), want: slog.LevelInfo},
		{name: "log level", contents: ptr("log_level: debug\n"), want: slog.LevelDebug},
		{name: "bad log level", contents: ptr("log_level: loud\n"), wantErr: true},
		{name: "unknown key", contents: ptr("log_levle: debug\n"), wantErr: true},
		{name: "invalid yaml", contents: ptr("log_level: [\n"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), DefaultPath)
			if tt.contents != nil {
				if err := os.WriteFile(path, []byte(*tt.contents), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := Load(path, tt.explicit)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && cfg.LogLevel != tt.want {
				t.Errorf("LogLevel = %v, want %v", cfg.LogLevel, tt.want)
			}
			wantCmd := tt.wantCmd
			if wantCmd == nil {
				wantCmd = []string{"claude", "-p"}
			}
			if err == nil && !slices.Equal(cfg.CriticCommand, wantCmd) {
				t.Errorf("CriticCommand = %v, want %v", cfg.CriticCommand, wantCmd)
			}
			wantReviewer := tt.wantReviewer
			if wantReviewer == nil {
				wantReviewer = []string{"claude", "-p", "--model", "sonnet", "--strict-mcp-config", "--tools", ""}
			}
			if err == nil && !slices.Equal(cfg.Reviewers[0].Command, wantReviewer) {
				t.Errorf("Reviewers[0].Command = %q, want %q", cfg.Reviewers[0].Command, wantReviewer)
			}
			if err == nil && cfg.ReviewOn() == tt.wantOff {
				t.Errorf("ReviewOn() = %v, want %v", cfg.ReviewOn(), !tt.wantOff)
			}
		})
	}
}

func ptr(s string) *string { return &s }
