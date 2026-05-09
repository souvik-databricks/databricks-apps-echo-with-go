package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

const query = "SELECT * FROM samples.nyctaxi.trips LIMIT 100"

type sqlReq struct {
	WarehouseID string `json:"warehouse_id"`
	Statement   string `json:"statement"`
	WaitTimeout string `json:"wait_timeout"`
	Disposition string `json:"disposition"`
}

type sqlResp struct {
	Status struct {
		State string `json:"state"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	} `json:"status"`
	Manifest struct {
		Schema struct {
			Columns []struct {
				Name string `json:"name"`
			} `json:"columns"`
		} `json:"schema"`
	} `json:"manifest"`
	Result struct {
		DataArray [][]any `json:"data_array"`
	} `json:"result"`
}

var page = template.Must(template.New("p").Parse(`<!doctype html>
<html><head><title>NYC Taxi Trips — Databricks SQL (Echo on Go)</title>
<style>
body{font-family:system-ui,-apple-system,sans-serif;background:#F9F7F4;margin:0;color:#1B3139}
.bar{background:#1B3139;color:#fff;padding:16px 24px;font-weight:700;display:flex;justify-content:space-between;align-items:center}
.tag{background:#FF3621;padding:4px 10px;border-radius:4px;font-size:12px;font-weight:600}
table{border-collapse:collapse;width:100%;font-family:ui-monospace,SFMono-Regular,monospace;font-size:12px}
th{background:#1B3139;color:#fff;padding:8px 12px;text-align:left;position:sticky;top:0}
td{padding:6px 12px;border-bottom:1px solid #F0EDEA}
tr:nth-child(even) td{background:#FFFFFF}
tr:nth-child(odd) td{background:#F9F7F4}
.wrap{padding:24px;overflow:auto;max-height:80vh}
.err{color:#B00020;padding:24px;font-family:ui-monospace,monospace}
.meta{padding:12px 24px;background:#FFFFFF;border-bottom:1px solid #F0EDEA;font-size:13px;color:#5F6B73}
</style></head><body>
<div class="bar"><span>NYC Taxi Trips — Databricks SQL</span><span class="tag">Echo on Go</span></div>
<div class="meta">Query: <code>{{.Query}}</code></div>
{{if .Err}}<div class="err">{{.Err}}</div>{{else}}
<div class="wrap"><table><thead><tr>{{range .Cols}}<th>{{.}}</th>{{end}}</tr></thead>
<tbody>{{range .Rows}}<tr>{{range .}}<td>{{.}}</td>{{end}}</tr>{{end}}</tbody></table></div>
{{end}}</body></html>`))

func index(c echo.Context) error {
	token := c.Request().Header.Get("X-Forwarded-Access-Token")
	host := os.Getenv("DATABRICKS_HOST")
	wh := os.Getenv("SQL_WAREHOUSE_ID")
	if token == "" {
		return c.HTML(http.StatusOK, renderErr("Missing X-Forwarded-Access-Token header (this app must run inside Databricks Apps)."))
	}
	if host == "" || wh == "" {
		return c.HTML(http.StatusOK, renderErr("Missing DATABRICKS_HOST or SQL_WAREHOUSE_ID env var."))
	}
	cols, rows, err := queryDatabricks(host, token, wh)
	if err != nil {
		return c.HTML(http.StatusOK, renderErr(err.Error()))
	}
	var buf bytes.Buffer
	_ = page.Execute(&buf, map[string]any{"Cols": cols, "Rows": rows, "Query": query})
	return c.HTMLBlob(http.StatusOK, buf.Bytes())
}

func renderErr(msg string) string {
	var buf bytes.Buffer
	_ = page.Execute(&buf, map[string]any{"Err": msg, "Query": query})
	return buf.String()
}

func queryDatabricks(host, token, wh string) ([]string, [][]any, error) {
	body, _ := json.Marshal(sqlReq{
		WarehouseID: wh,
		Statement:   query,
		WaitTimeout: "30s",
		Disposition: "INLINE",
	})
	hostNoScheme := strings.TrimPrefix(strings.TrimPrefix(host, "https://"), "http://")
	url := fmt.Sprintf("https://%s/api/2.0/sql/statements/", hostNoScheme)
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var r sqlResp
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, nil, fmt.Errorf("decode: %w (body: %s)", err, raw)
	}
	if r.Status.State == "FAILED" && r.Status.Error != nil {
		return nil, nil, fmt.Errorf("query failed: %s", r.Status.Error.Message)
	}
	cols := make([]string, len(r.Manifest.Schema.Columns))
	for i, col := range r.Manifest.Schema.Columns {
		cols[i] = col.Name
	}
	return cols, r.Result.DataArray, nil
}

func main() {
	port := os.Getenv("DATABRICKS_APP_PORT")
	if port == "" {
		port = "8080"
	}
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.GET("/", index)
	addr := "0.0.0.0:" + port
	log.Printf("listening on %s", addr)
	if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
