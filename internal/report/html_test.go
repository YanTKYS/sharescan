package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/yantkys/sharescan/internal/config"
	"github.com/yantkys/sharescan/internal/model"
)

func fixture() (model.ScanResult, config.Config) {
	mt := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	evil := `/共有/<script>alert(1)</script>/a&b"c.txt`
	return model.ScanResult{
		Targets:    []string{"/共有"},
		ScannedAt:  mt,
		TotalFiles: 3,
		TotalSize:  0,
		ErrorCount: 1,
		LargeFiles: []model.FileInfo{{Path: evil, Size: 3 << 30, ModTime: mt}},
		DuplicateGroups: []model.DuplicateGroup{
			{GroupNo: 1, FileCount: 2, FileSize: 0, TotalSize: 0, Hash: "", Paths: []string{evil, `\\srv\x\<b>.txt`}},
		},
		ExtSummary: []model.ExtStats{{Ext: "<x>", FileCount: 3, TotalSize: 0}},
		ScanErrors: []model.ScanError{{Path: evil, Error: "denied <b>"}},
	}, config.DefaultConfig()
}

func TestRenderHTMLEscapesAndKeepsUnknownApart(t *testing.T) {
	res, cfg := fixture()
	var buf bytes.Buffer
	if err := renderHTML(&buf, res, cfg); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, bad := range []string{"<script>alert", "<b>.txt", "denied <b>", "<x>"} {
		if strings.Contains(out, bad) {
			t.Errorf("unescaped %q in output", bad)
		}
	}
	if !strings.Contains(out, "未計算") {
		t.Error("empty hash must be shown as 未計算, not blank")
	}
	if !strings.Contains(out, `<span class="unknown">—</span>`) {
		t.Error("share against a zero total must be shown as unknown (—), not 0")
	}
	if strings.Contains(out, "http://") || strings.Contains(out, "https://") || strings.Contains(out, "<script") {
		t.Error("report must not depend on external resources or scripts")
	}
}
