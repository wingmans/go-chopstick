// Package chart renders reusable canvas charts for bars, prices, and rates.
package chart

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	Script     = "/assets/chart/chart.js"
	Stylesheet = "/assets/chart/chart.css"
)

//go:embed chart.html chart.js chart.css
var assets embed.FS

// RegisterAssets serves the script and stylesheet to pages that embed a chart.
func RegisterAssets(mux *http.ServeMux) {
	handler := http.StripPrefix("/assets/chart/", http.FileServerFS(assets))
	mux.Handle("GET "+Script, handler)
	mux.Handle("GET "+Stylesheet, handler)
}

type Bar struct {
	At     time.Time `json:"timestamp"`
	Open   float64   `json:"open"`
	High   float64   `json:"high"`
	Low    float64   `json:"low"`
	Close  float64   `json:"close"`
	Volume int64     `json:"volume"`
}

type Rate struct {
	Date  string  `json:"date"`
	Value float64 `json:"rate"`
}

// Price is a closing price and optional volume on an ISO trading date.
type Price struct {
	Date   string  `json:"date"`
	Value  float64 `json:"price"`
	Volume *int64  `json:"volume,omitempty"`
}

// Candle is one daily observation. Missing fields remain separate from zero.
type Candle struct {
	Date   string   `json:"date"`
	Open   *float64 `json:"open"`
	High   *float64 `json:"high"`
	Low    *float64 `json:"low"`
	Close  float64  `json:"close"`
	Volume *int64   `json:"volume"`
}

// Event annotates a date in a series with a short marker and a hover label.
type Event struct {
	Date   string `json:"date"`
	Marker string `json:"marker"`
	Label  string `json:"label"`
}

// Range supplies a chart navigation choice and its host routes. Fragment is optional
// and enables an HTMX request where the host has configured a swap target.
type Range struct {
	Label    string
	Href     string
	Fragment string
	Selected bool
}

type Options struct {
	Ranges      []Range
	Events      []Event
	AverageForm *AverageForm
	Averages    []MovingAverage
}

// Renderer produces standalone chart fragments. Include Stylesheet and defer
// Script once on each page that uses the fragments.
type Renderer struct {
	template *template.Template
}

func New() *Renderer {
	funcs := template.FuncMap{
		"comparisonPercent": comparisonPercent,
		"number": func(value float64, digits int) string {
			return groupDigits(strconv.FormatFloat(value, 'f', digits, 64))
		},
		"volume": func(value int64) string {
			return groupDigits(strconv.FormatInt(value, 10))
		},
		"optionalPrice": func(value *float64) string {
			if value == nil {
				return "—"
			}

			return groupDigits(strconv.FormatFloat(*value, 'f', 2, 64))
		},
		"optionalVolume": func(value *int64) string {
			if value == nil {
				return "—"
			}

			return groupDigits(strconv.FormatInt(*value, 10))
		},
	}

	return &Renderer{template: template.Must(template.New("chart.html").Funcs(funcs).ParseFS(assets, "chart.html"))}
}

type plot struct {
	Options

	Mode         string
	JSON         json.RawMessage
	Bar          Bar
	Candle       Candle
	Daily        dailyReadout
	Comparison   comparisonReadout
	AverageReads []averageReadout
	AveragesJSON json.RawMessage
	EventsJSON   json.RawMessage
	Message      string
}

type dailyReadout struct {
	Key    string
	Label  string
	Units  string
	Date   string
	Value  float64
	Digits int
	Volume *int64
}

// OHLCV renders bars in time order, with the latest bar last.
func (r *Renderer) OHLCV(w io.Writer, bars []Bar, intraday bool, opts Options) error {
	if len(bars) == 0 {
		return r.Empty(w, "", opts.Ranges...)
	}

	mode := "daily"
	if intraday {
		mode = "intraday"
	}

	return r.render(w, plot{Mode: mode, Bar: bars[len(bars)-1], Options: opts}, bars)
}

// Rates renders ISO publication dates in order, with the latest rate last.
func (r *Renderer) Rates(w io.Writer, rates []Rate, units string, opts Options) error {
	if len(rates) == 0 {
		return r.Empty(w, "", opts.Ranges...)
	}

	latest := rates[len(rates)-1]

	return r.render(w, plot{Mode: "forex", Options: opts, Daily: dailyReadout{
		Key: "rate", Label: "Rate", Units: units, Date: latest.Date, Value: latest.Value, Digits: 4,
	}}, rates)
}

// Prices renders daily prices in date order, with the latest price last.
func (r *Renderer) Prices(w io.Writer, prices []Price, label, currency string, opts Options) error {
	if len(prices) == 0 {
		return r.Empty(w, "", opts.Ranges...)
	}

	latest := prices[len(prices)-1]

	return r.render(w, plot{Mode: "price", Options: opts, Daily: dailyReadout{
		Key: "price", Label: label, Units: currency, Date: latest.Date, Value: latest.Value, Digits: 2, Volume: latest.Volume,
	}}, prices)
}

// Candles renders daily candles and available volumes in date order.
func (r *Renderer) Candles(w io.Writer, bars []Candle, opts Options) error {
	if len(bars) == 0 {
		return r.Empty(w, "", opts.Ranges...)
	}

	view := plot{Mode: "candles", Candle: bars[len(bars)-1], Options: opts}
	complete := 0

	for _, bar := range bars {
		if bar.complete() {
			complete++
		}
	}

	view.Message = candleNotice(complete, len(bars))

	return r.render(w, view, bars)
}

func (bar Candle) complete() bool {
	return bar.Open != nil && bar.High != nil && bar.Low != nil
}

func candleNotice(complete, total int) string {
	if complete == total {
		return ""
	}

	return fmt.Sprintf(
		"Full candles for %d of %d sessions. Where available, a left tick marks the open and a right tick marks the close.",
		complete, total,
	)
}

// Empty renders the available time ranges alongside a message.
func (r *Renderer) Empty(w io.Writer, message string, ranges ...Range) error {
	if message == "" {
		message = "No chart observations for this range."
	}

	return r.template.Execute(w, plot{Ranges: ranges, Message: message})
}

func (r *Renderer) render(w io.Writer, view plot, points any) error {
	data, err := json.Marshal(points)
	if err != nil {
		return err
	}

	view.JSON = data
	if len(view.Averages) > 0 {
		view.AveragesJSON, err = json.Marshal(view.Averages)
		if err != nil {
			return err
		}

		for _, series := range view.Averages {
			readout := averageReadout{Period: series.Period}
			if len(series.Values) > 0 {
				readout.Latest = &series.Values[len(series.Values)-1]
			}

			view.AverageReads = append(view.AverageReads, readout)
		}
	}

	if len(view.Events) > 0 {
		view.EventsJSON, err = json.Marshal(view.Events)
		if err != nil {
			return err
		}
	}

	return r.template.Execute(w, view)
}

func groupDigits(value string) string {
	integer, fraction, decimal := strings.Cut(value, ".")
	sign := ""

	if strings.HasPrefix(integer, "-") {
		sign, integer = integer[:1], integer[1:]
	}

	var grouped strings.Builder

	grouped.WriteString(sign)

	for i := range len(integer) {
		if i > 0 && (len(integer)-i)%3 == 0 {
			grouped.WriteByte(',')
		}

		grouped.WriteByte(integer[i])
	}

	if decimal {
		grouped.WriteByte('.')
		grouped.WriteString(fraction)
	}

	return grouped.String()
}
