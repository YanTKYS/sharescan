package report

import (
	"fmt"
	"html/template"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/yantkys/sharescan/internal/config"
	"github.com/yantkys/sharescan/internal/model"
	"github.com/yantkys/sharescan/internal/util"
)

const htmlTmpl = `<!DOCTYPE html>
<html lang="ja">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>共有フォルダ棚卸レポート</title>
<style>
:root { --ink: #27372e; --ground: #f8f3e6; --accent: #963d19; --sub: #e3b247; --muted: #4f5f55; --rule: #cbc3ab; }
* { box-sizing: border-box; margin: 0; padding: 0; }
body { font-family: "Meiryo", "MS PGothic", sans-serif; font-size: 14px; line-height: 1.6; color: var(--ink); background: var(--ground); }
.container { max-width: 1200px; margin: 0 auto; padding: 24px; }
h1, h2 { font-family: "游明朝", "Yu Mincho", "Hiragino Mincho ProN", "MS PMincho", serif; font-weight: bold; }
h1 { font-size: 26px; line-height: 1.4; }
.subtitle { font-size: 12px; color: var(--muted); margin-bottom: 8px; }
section { margin-top: 24px; }
h2 { font-size: 18px; line-height: 1.5; padding-bottom: 4px; margin-bottom: 8px; border-bottom: 2px solid var(--ink); }
.tally { font-size: 13px; margin-bottom: 8px; }
.tally b, .num { font-variant-numeric: tabular-nums; font-feature-settings: "tnum"; }
table { width: 100%; border-collapse: collapse; margin-bottom: 8px; }
.grid { table-layout: fixed; }
th, td { padding: 8px; border-bottom: 1px solid var(--rule); vertical-align: top; text-align: left; font-weight: normal; overflow-wrap: anywhere; }
thead th { font-size: 12px; font-weight: bold; border-bottom: 2px solid var(--ink); }
tbody th { font-weight: bold; }
tbody tr:hover > * { background: rgba(227, 178, 71, 0.22); }
.num { text-align: right; white-space: nowrap; }
thead th.num { white-space: normal; }
.w-id { width: 80px; }
.w-count { width: 96px; }
.w-size { width: 120px; }
.w-time { width: 160px; }
.w-name { width: 200px; }
.w-share { width: 220px; }
.w-hash { width: 232px; }
.dir { color: var(--muted); }
.base { font-weight: bold; }
.paths { list-style: none; }
.paths li + li { margin-top: 4px; }
.hash { font-family: Consolas, "MS Gothic", monospace; font-size: 11px; }
.unknown { color: var(--muted); }
.share { display: flex; align-items: center; justify-content: flex-end; gap: 8px; }
.share > span:last-child { flex: 0 0 4em; text-align: right; }
.bar { flex: 0 0 96px; height: 8px; border: 1px solid var(--ink); background: #fff; }
.bar i { display: block; height: 100%; background: var(--sub); }
.summary { max-width: 520px; }
.summary th { font-weight: bold; white-space: nowrap; }
.summary .unit { width: 72px; white-space: nowrap; color: var(--muted); }
.warn { color: var(--accent); font-weight: bold; }
.truncated { color: var(--accent); font-size: 12px; margin-top: 4px; }
.note-box { border: 1px solid var(--ink); border-left: 4px solid var(--accent); padding: 12px 16px; }
.note-box p { margin-bottom: 8px; line-height: 1.7; }
.note-box p:last-child { margin-bottom: 0; }
.footer { margin-top: 32px; font-size: 11px; color: var(--muted); text-align: right; }
.sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }
:focus-visible { outline: 3px solid var(--ink); outline-offset: 2px; }
@media (forced-colors: active) { .bar i { forced-color-adjust: none; background: Highlight; } }
@media (max-width: 720px) {
.container { padding: 16px; }
.summary th { white-space: normal; }
h1 { font-size: 22px; }
.grid, .grid tbody, .grid tr, .grid th, .grid td { display: block; width: auto; }
.grid thead { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); }
.grid tr { padding: 12px 0; border-bottom: 2px solid var(--ink); }
.grid tbody th, .grid td { padding: 4px 0; border: 0; }
.grid tbody th::before { content: attr(data-label) " "; color: var(--muted); font-weight: normal; font-size: 12px; }
.grid td { display: grid; grid-template-columns: 9em 1fr; gap: 8px; }
.grid td::before { content: attr(data-label); color: var(--muted); font-size: 12px; }
.grid td.num { text-align: right; }
.grid td.num::before { text-align: left; }
}
</style>
</head>
<body>
<div class="container">
<h1>共有フォルダ棚卸レポート</h1>
<div class="subtitle">生成日時: {{.ScannedAtStr}} &nbsp;|&nbsp; sharescan v0.1.0</div>

<!-- 1. 概要 -->
<section aria-labelledby="h-summary">
<h2 id="h-summary">1. 概要 (Summary)</h2>
<table class="summary" aria-labelledby="h-summary">
<thead class="sr"><tr><th scope="col">項目</th><th scope="col" class="num">値</th><th scope="col">単位</th></tr></thead>
<tbody>
<tr><th scope="row">走査日時</th><td class="num">{{.ScannedAtStr}}</td><td class="unit"></td></tr>
<tr><th scope="row">対象フォルダ数</th><td class="num">{{.TargetCount}}</td><td class="unit">件</td></tr>
<tr><th scope="row">総ファイル数</th><td class="num">{{.TotalFilesStr}}</td><td class="unit">件</td></tr>
<tr><th scope="row">総フォルダ数</th><td class="num">{{.TotalDirsStr}}</td><td class="unit">件</td></tr>
<tr><th scope="row">総容量</th><td class="num">{{.TotalSizeNum}}</td><td class="unit">{{.TotalSizeUnit}}</td></tr>
<tr><th scope="row">大容量ファイル数</th><td class="num">{{.LargeFilesCountStr}}</td><td class="unit">件</td></tr>
<tr><th scope="row">重複候補グループ数</th><td class="num">{{.DupGroupsCountStr}}</td><td class="unit">グループ</td></tr>
<tr><th scope="row">長パス候補数</th><td class="num">{{.LongPathsCountStr}}</td><td class="unit">件</td></tr>
<tr><th scope="row">古いファイル候補数</th><td class="num">{{.OldFilesCountStr}}</td><td class="unit">件</td></tr>
<tr><th scope="row">走査エラー数</th><td class="num{{if gt .Result.ErrorCount 0}} warn{{end}}">{{if gt .Result.ErrorCount 0}}<span aria-hidden="true">▲ </span><span class="sr">注意: </span>{{end}}{{.ErrorCountStr}}</td><td class="unit">件</td></tr>
</tbody>
</table>
</section>

<!-- 2. 対象フォルダ -->
<section aria-labelledby="h-targets">
<h2 id="h-targets">2. 対象フォルダ (Target Folders)</h2>
<table class="grid" aria-labelledby="h-targets">
<thead><tr><th scope="col" class="w-id">#</th><th scope="col">フォルダパス</th></tr></thead>
<tbody>
{{range $i, $t := .Result.Targets}}<tr><th scope="row" data-label="#">{{add $i 1}}</th><td data-label="フォルダパス">{{pathhtml $t}}</td></tr>
{{end}}</tbody>
</table>
</section>

<!-- 3. 大容量ファイル -->
<section aria-labelledby="h-large">
<h2 id="h-large">3. 容量上位ファイル・大容量ファイル (Large Files ≥ {{.LargeThresholdStr}})</h2>
{{if .LargeFiles}}
<p class="tally">該当 <b>{{.LargeFilesCountStr}}</b> 件</p>
<table class="grid" aria-labelledby="h-large">
<thead><tr><th scope="col" class="w-id">#</th><th scope="col" class="w-name">ファイル名</th><th scope="col" class="num w-size">サイズ ({{.LargeUnit}})</th><th scope="col" class="w-time">最終更新日時</th><th scope="col">フルパス</th></tr></thead>
<tbody>
{{range $i, $f := .LargeFiles}}<tr>
<th scope="row" data-label="#">{{add $i 1}}</th>
<td data-label="ファイル名">{{basename $f.Path}}</td>
<td class="num" data-label="サイズ ({{$.LargeUnit}})">{{fmtsizeu $f.Size $.LargeUnit}}</td>
<td class="num" data-label="最終更新日時">{{fmttime $f.ModTime}}</td>
<td data-label="フルパス">{{pathhtml $f.Path}}</td>
</tr>
{{end}}</tbody>
</table>
{{if .LargeFilesTruncated}}<div class="truncated">※ 表示を {{.MaxRows}} 件に制限しています。全件はCSVファイルを参照してください。</div>{{end}}
{{else}}<p>該当なし</p>{{end}}
</section>

<!-- 4. 重複ファイル候補 -->
<section aria-labelledby="h-dup">
<h2 id="h-dup">4. 重複ファイル候補 (Duplicate Candidates)</h2>
{{if .DuplicateGroups}}
<p class="tally">該当 <b>{{.DupGroupsCountStr}}</b> グループ</p>
<table class="grid" aria-labelledby="h-dup">
<thead><tr><th scope="col" class="w-id">グループ</th><th scope="col" class="num w-count">ファイル数</th><th scope="col" class="num w-size">ファイルサイズ ({{.DupFileUnit}})</th><th scope="col" class="num w-size">グループ合計 ({{.DupTotalUnit}})</th><th scope="col">ファイルパス</th><th scope="col" class="w-hash">ハッシュ値</th></tr></thead>
<tbody>
{{range .DuplicateGroups}}{{$g := .}}<tr>
<th scope="row" data-label="グループ">{{$g.GroupNo}}</th>
<td class="num" data-label="ファイル数">{{$g.FileCount}}</td>
<td class="num" data-label="ファイルサイズ ({{$.DupFileUnit}})">{{fmtsizeu $g.FileSize $.DupFileUnit}}</td>
<td class="num" data-label="グループ合計 ({{$.DupTotalUnit}})">{{fmtsizeu $g.TotalSize $.DupTotalUnit}}</td>
<td data-label="ファイルパス"><ul class="paths">{{range $g.Paths}}<li>{{pathhtml .}}</li>{{end}}</ul></td>
<td data-label="ハッシュ値">{{if $g.Hash}}<span class="hash">{{$g.Hash}}</span>{{else}}<span class="unknown">未計算</span>{{end}}</td>
</tr>
{{end}}</tbody>
</table>
{{if .DupGroupsTruncated}}<div class="truncated">※ 表示を {{.MaxRows}} 件に制限しています。全件はCSVファイルを参照してください。</div>{{end}}
{{else}}<p>該当なし</p>{{end}}
</section>

<!-- 5. 拡張子別集計 -->
<section aria-labelledby="h-ext">
<h2 id="h-ext">5. 拡張子別集計 (Extension Summary)</h2>
{{if .ExtRows}}
<p class="tally">分母: 総ファイル数 <b>{{.TotalFilesStr}}</b> 件 ／ 総容量 <b>{{.TotalSizeNum}}</b> {{.TotalSizeUnit}} ／ 拡張子 <b>{{.ExtCountStr}}</b> 種</p>
<table class="grid" aria-labelledby="h-ext">
<thead><tr><th scope="col" class="w-name">拡張子</th><th scope="col" class="num w-count">ファイル数</th><th scope="col" class="num w-size">合計容量 ({{.ExtUnit}})</th><th scope="col" class="num w-share">容量割合 (%)</th></tr></thead>
<tbody>
{{range .ExtRows}}<tr>
<th scope="row" data-label="拡張子">{{.Ext}}</th>
<td class="num" data-label="ファイル数">{{.FileCount}}</td>
<td class="num" data-label="合計容量 ({{$.ExtUnit}})">{{.Size}}</td>
<td class="num" data-label="容量割合 (%)">{{if .HasShare}}<span class="share"><span class="bar" aria-hidden="true"><i style="width: {{.BarWidth}}%"></i></span><span>{{.Share}}</span></span>{{else}}<span class="unknown">—</span>{{end}}</td>
</tr>
{{end}}</tbody>
</table>
{{if .ExtSummaryTruncated}}<div class="truncated">※ 表示を {{.MaxRows}} 件に制限しています。全件はCSVファイルを参照してください。</div>{{end}}
{{else}}<p>該当なし</p>{{end}}
</section>

<!-- 6. 長パス候補 -->
<section aria-labelledby="h-long">
<h2 id="h-long">6. 長パス候補 (Long Path Candidates ≥ {{.LongPathThreshold}} 文字)</h2>
{{if .LongPaths}}
<p class="tally">該当 <b>{{.LongPathsCountStr}}</b> 件</p>
<table class="grid" aria-labelledby="h-long">
<thead><tr><th scope="col" class="w-id">#</th><th scope="col" class="num w-count">文字数</th><th scope="col" class="num w-size">サイズ ({{.LongUnit}})</th><th scope="col" class="w-time">最終更新日時</th><th scope="col">フルパス</th></tr></thead>
<tbody>
{{range $i, $f := .LongPaths}}<tr>
<th scope="row" data-label="#">{{add $i 1}}</th>
<td class="num" data-label="文字数">{{pathlen $f.Path}}</td>
<td class="num" data-label="サイズ ({{$.LongUnit}})">{{fmtsizeu $f.Size $.LongUnit}}</td>
<td class="num" data-label="最終更新日時">{{fmttime $f.ModTime}}</td>
<td data-label="フルパス">{{pathhtml $f.Path}}</td>
</tr>
{{end}}</tbody>
</table>
{{if .LongPathsTruncated}}<div class="truncated">※ 表示を {{.MaxRows}} 件に制限しています。全件はCSVファイルを参照してください。</div>{{end}}
{{else}}<p>該当なし</p>{{end}}
</section>

<!-- 7. 古いファイル候補 -->
<section aria-labelledby="h-old">
<h2 id="h-old">7. 古いファイル候補 (Old Files — 最終更新 {{.OldFileYears}} 年以上前)</h2>
{{if .OldFiles}}
<p class="tally">該当 <b>{{.OldFilesCountStr}}</b> 件</p>
<table class="grid" aria-labelledby="h-old">
<thead><tr><th scope="col" class="w-id">#</th><th scope="col" class="w-name">ファイル名</th><th scope="col" class="num w-size">サイズ ({{.OldUnit}})</th><th scope="col" class="w-time">最終更新日時</th><th scope="col">フルパス</th></tr></thead>
<tbody>
{{range $i, $f := .OldFiles}}<tr>
<th scope="row" data-label="#">{{add $i 1}}</th>
<td data-label="ファイル名">{{basename $f.Path}}</td>
<td class="num" data-label="サイズ ({{$.OldUnit}})">{{fmtsizeu $f.Size $.OldUnit}}</td>
<td class="num" data-label="最終更新日時">{{fmttime $f.ModTime}}</td>
<td data-label="フルパス">{{pathhtml $f.Path}}</td>
</tr>
{{end}}</tbody>
</table>
{{if .OldFilesTruncated}}<div class="truncated">※ 表示を {{.MaxRows}} 件に制限しています。全件はCSVファイルを参照してください。</div>{{end}}
{{else}}<p>該当なし</p>{{end}}
</section>

<!-- 8. 走査エラー -->
<section aria-labelledby="h-err">
<h2 id="h-err">8. 走査エラー (Scan Errors)</h2>
{{if .ScanErrors}}
<p class="tally warn">該当 <b>{{.ErrorCountStr}}</b> 件</p>
<table class="grid" aria-labelledby="h-err">
<thead><tr><th scope="col" class="w-id">#</th><th scope="col">パス</th><th scope="col">エラー内容</th></tr></thead>
<tbody>
{{range $i, $e := .ScanErrors}}<tr>
<th scope="row" data-label="#">{{add $i 1}}</th>
<td data-label="パス">{{pathhtml $e.Path}}</td>
<td data-label="エラー内容">{{$e.Error}}</td>
</tr>
{{end}}</tbody>
</table>
{{if .ScanErrorsTruncated}}<div class="truncated">※ 表示を {{.MaxRows}} 件に制限しています。全件はCSVファイルを参照してください。</div>{{end}}
{{else}}<p>走査エラーなし</p>{{end}}
</section>

<!-- 9. 注意事項 -->
<section aria-labelledby="h-notes">
<h2 id="h-notes">9. 注意事項 (Notes)</h2>
<div class="note-box">
<p>このレポートは共有フォルダの棚卸を目的としたものです。</p>
<p>本ツールはファイルの削除・移動・リネーム・権限変更を行いません。</p>
<p>重複ファイルは機械的に抽出した候補であり、削除可否は業務所管部署で確認してください。</p>
<p>ファイル名やパスに個人情報・機密情報が含まれる可能性があるため、レポートの取扱いに注意してください。</p>
</div>
</section>

<div class="footer">sharescan v0.1.0 &mdash; 生成: {{.ScannedAtStr}}</div>
</div>
</body>
</html>
`

// extRow is one pre-formatted row of the extension summary table.
type extRow struct {
	Ext       string
	FileCount string
	Size      string
	Share     string
	BarWidth  string
	HasShare  bool
}

// templateData holds all values passed to the HTML template.
type templateData struct {
	Result              model.ScanResult
	ScannedAtStr        string
	TargetCount         int
	TotalFilesStr       string
	TotalDirsStr        string
	TotalSizeNum        string
	TotalSizeUnit       string
	LargeFilesCountStr  string
	DupGroupsCountStr   string
	ExtCountStr         string
	LongPathsCountStr   string
	OldFilesCountStr    string
	ErrorCountStr       string
	LargeThresholdStr   string
	LongPathThreshold   int
	OldFileYears        int
	MaxRows             int
	LargeUnit           string
	DupFileUnit         string
	DupTotalUnit        string
	ExtUnit             string
	LongUnit            string
	OldUnit             string
	LargeFiles          []model.FileInfo
	DuplicateGroups     []model.DuplicateGroup
	ExtRows             []extRow
	LongPaths           []model.FileInfo
	OldFiles            []model.FileInfo
	ScanErrors          []model.ScanError
	LargeFilesTruncated bool
	DupGroupsTruncated  bool
	ExtSummaryTruncated bool
	LongPathsTruncated  bool
	OldFilesTruncated   bool
	ScanErrorsTruncated bool
}

// GenerateHTML writes an HTML report for result to outputPath.
func GenerateHTML(result model.ScanResult, cfg config.Config, outputPath string) error {
	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("レポートファイルの作成に失敗しました: %w", err)
	}
	defer f.Close()
	return renderHTML(f, result, cfg)
}

// renderHTML renders the report for result to w.
func renderHTML(w io.Writer, result model.ScanResult, cfg config.Config) error {
	funcs := template.FuncMap{
		"add":      func(a, b int) int { return a + b },
		"basename": baseName,
		"fmtsizeu": util.FormatSizeIn,
		"fmttime":  func(t interface{ Format(string) string }) string { return t.Format("2006-01-02 15:04:05") },
		"pathlen":  func(s string) int { return len(s) },
		"pathhtml": pathHTML,
	}

	tmpl, err := template.New("report").Funcs(funcs).Parse(htmlTmpl)
	if err != nil {
		return fmt.Errorf("テンプレート解析エラー: %w", err)
	}

	maxRows := cfg.MaxRowsInHtml
	if maxRows <= 0 {
		maxRows = 100
	}

	largeFiles, largeTrunc := limitFileInfos(result.LargeFiles, maxRows)
	dupGroups, dupTrunc := limitDupGroups(result.DuplicateGroups, maxRows)
	extSummary, extTrunc := limitExtStats(result.ExtSummary, maxRows)
	longPaths, longTrunc := limitFileInfos(result.LongPaths, maxRows)
	oldFiles, oldTrunc := limitFileInfos(result.OldFiles, maxRows)
	scanErrors, errTrunc := limitScanErrors(result.ScanErrors, maxRows)

	totalUnit := util.SizeUnit(result.TotalSize)
	extUnit := util.SizeUnit(maxExtSize(extSummary))

	data := templateData{
		Result:              result,
		ScannedAtStr:        result.ScannedAt.Format("2006-01-02 15:04:05"),
		TargetCount:         len(result.Targets),
		TotalFilesStr:       util.FormatNumber(result.TotalFiles),
		TotalDirsStr:        util.FormatNumber(result.TotalDirs),
		TotalSizeNum:        util.FormatSizeIn(result.TotalSize, totalUnit),
		TotalSizeUnit:       totalUnit,
		LargeFilesCountStr:  util.FormatNumber(int64(len(result.LargeFiles))),
		DupGroupsCountStr:   util.FormatNumber(int64(len(result.DuplicateGroups))),
		ExtCountStr:         util.FormatNumber(int64(len(result.ExtSummary))),
		LongPathsCountStr:   util.FormatNumber(int64(len(result.LongPaths))),
		OldFilesCountStr:    util.FormatNumber(int64(len(result.OldFiles))),
		ErrorCountStr:       util.FormatNumber(result.ErrorCount),
		LargeThresholdStr:   fmt.Sprintf("%d MB", cfg.LargeFileThresholdMB),
		LongPathThreshold:   cfg.LongPathThreshold,
		OldFileYears:        cfg.OldFileYears,
		MaxRows:             maxRows,
		LargeUnit:           util.SizeUnit(maxFileSize(largeFiles)),
		DupFileUnit:         "B",
		DupTotalUnit:        "B",
		ExtUnit:             extUnit,
		LongUnit:            "B",
		OldUnit:             "B",
		LargeFiles:          largeFiles,
		DuplicateGroups:     dupGroups,
		ExtRows:             buildExtRows(extSummary, extUnit, result.TotalSize),
		LongPaths:           longPaths,
		OldFiles:            oldFiles,
		ScanErrors:          scanErrors,
		LargeFilesTruncated: largeTrunc,
		DupGroupsTruncated:  dupTrunc,
		ExtSummaryTruncated: extTrunc,
		LongPathsTruncated:  longTrunc,
		OldFilesTruncated:   oldTrunc,
		ScanErrorsTruncated: errTrunc,
	}

	if err := tmpl.Execute(w, data); err != nil {
		return fmt.Errorf("テンプレート出力エラー: %w", err)
	}
	return nil
}

// Tables whose rows range from empty files to very large ones (duplicates,
// long paths, old files) show exact bytes: a scaled unit would round small
// files to 0.0 and hide the difference between "small" and "empty".

// buildExtRows formats the extension summary. The share of each extension is
// relative to the total size of the scan; it is unknown (not 0) when the total
// is zero.
func buildExtRows(stats []model.ExtStats, unit string, totalSize int64) []extRow {
	rows := make([]extRow, 0, len(stats))
	for _, st := range stats {
		r := extRow{
			Ext:       st.Ext,
			FileCount: util.FormatNumber(st.FileCount),
			Size:      util.FormatSizeIn(st.TotalSize, unit),
		}
		if pct, ok := util.Percent(st.TotalSize, totalSize); ok {
			r.HasShare = true
			r.Share = util.FormatPercent(pct)
			r.BarWidth = strconv.FormatFloat(math.Min(pct, 100), 'f', 1, 64)
		}
		rows = append(rows, r)
	}
	return rows
}

func maxFileSize(items []model.FileInfo) int64 {
	var m int64
	for _, it := range items {
		if it.Size > m {
			m = it.Size
		}
	}
	return m
}

func maxExtSize(items []model.ExtStats) int64 {
	var m int64
	for _, it := range items {
		if it.TotalSize > m {
			m = it.TotalSize
		}
	}
	return m
}

func isPathSep(r rune) bool { return r == '/' || r == '\\' }

// baseName returns the last element of a path, treating both "/" and "\\" as
// separators so that Windows paths are split the same way on any platform.
func baseName(p string) string {
	if i := strings.LastIndexFunc(p, isPathSep); i >= 0 {
		return p[i+1:]
	}
	return p
}

// pathHTML renders a path with the folder part muted and the file name
// emphasised, and with break opportunities after each separator. All parts
// are HTML-escaped.
func pathHTML(p string) template.HTML {
	dir, base := "", p
	if i := strings.LastIndexFunc(p, isPathSep); i >= 0 {
		dir, base = p[:i+1], p[i+1:]
	}
	var b strings.Builder
	b.WriteString(`<span class="path">`)
	if dir != "" {
		b.WriteString(`<span class="dir">`)
		rest := dir
		for rest != "" {
			i := strings.IndexFunc(rest, isPathSep)
			b.WriteString(template.HTMLEscapeString(rest[:i+1]))
			b.WriteString("<wbr>")
			rest = rest[i+1:]
		}
		b.WriteString(`</span>`)
	}
	b.WriteString(`<span class="base">`)
	b.WriteString(template.HTMLEscapeString(base))
	b.WriteString(`</span></span>`)
	return template.HTML(b.String())
}

func limitFileInfos(items []model.FileInfo, max int) ([]model.FileInfo, bool) {
	if len(items) > max {
		return items[:max], true
	}
	return items, false
}

func limitDupGroups(items []model.DuplicateGroup, max int) ([]model.DuplicateGroup, bool) {
	if len(items) > max {
		return items[:max], true
	}
	return items, false
}

func limitExtStats(items []model.ExtStats, max int) ([]model.ExtStats, bool) {
	if len(items) > max {
		return items[:max], true
	}
	return items, false
}

func limitScanErrors(items []model.ScanError, max int) ([]model.ScanError, bool) {
	if len(items) > max {
		return items[:max], true
	}
	return items, false
}
