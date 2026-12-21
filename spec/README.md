# ntcharts/spec

Package `spec` defines a **neutral, surface-agnostic chart specification** for
ntcharts. A single `Spec` value describes a chart (type, axes, data, options,
theme) and can be rendered to multiple surfaces from the same source of
truth:

- **Terminal** — via `spec.Build(s)` → an ntcharts model (`*barchart.Model`,
  `*linechart.Model`, `*timeserieslinechart.Model`,
  `*heatmap.Model`, …)
- **Web** — via `echarts.ToECharts(s)` → a go-echarts/v2 chart (`*charts.Bar`,
  `*charts.Line`, …). This surface lives in its own module,
  `github.com/NimbleMarkets/ntcharts/spec/echarts/v2` (directory
  [`spec/echarts`](https://github.com/NimbleMarkets/ntcharts/tree/v2.11.0/spec/echarts)), so the go-echarts dependency is only pulled
  in by programs that render to the web; terminal consumers of
  `github.com/NimbleMarkets/ntcharts/v2/spec` never see it. It is released
  alongside the root module with the `spec/echarts/v2.X.Y` tag.

Specs are JSON-marshalable so they can be persisted, transported over the
wire, or authored in configuration files. Zero-valued option structs are
omitted; pointer fields preserve explicit zero pins and precision. A series'
`values` field is always emitted (`null` for a nil slice, `[]` for an empty
non-nil slice), including OHLC series whose points live in `ohlc`.

## OHLC volume panel

Set `Options.Volume = true` and supply `OHLCPoint.V` pointers:

```go
volume := 12300.0
s := spec.Spec{
    Type: spec.ChartTypeOHLC, Width: 80, Height: 24,
    Options: spec.Options{Volume: true},
    Data: spec.Data{Series: []spec.Series{{Name: "Price", OHLC: []spec.OHLCPoint{
        {T: "2026-01-05", O: 100, H: 108, L: 97, C: 105, V: &volume},
    }}}},
}
built, err := spec.Build(s)
if err != nil { /* handle error */ }
model := built.(*spec.OHLCModel)
fmt.Println(model.View())
model.Resize(100, 30) // redraws both panels
```

JSON uses `"v":12300` on a point and `"options":{"volume":true}`.
`V == nil` means missing, while a pointer to zero means known zero; neither
paints a terminal bar. Values must be finite and non-negative, even when the
panel is disabled. `Volume` is valid only on OHLC specs. Both new fields are
omitted at their zero values, preserving existing JSON.

With the option off, or with every `V` nil, `Build` returns the original
`*timeserieslinechart.Model` and preserves its rendering. Otherwise it returns
`*spec.OHLCModel`, with `View`, `Draw`, `Resize(w, h)` and an `Update` method
that handles `tea.WindowSizeMsg`. It retains the spec for redraw; independent
panel pan/zoom is not supported. Initial builds require at least seven rows
and sufficient width for the axes. Resizing too small blanks the canvas;
resizing larger restores both panels.

The terminal reserves roughly a quarter of the plot rows for volume. Both
panels use the same time scale, Y-axis gutter, candle body width (1–7 columns),
edge inset and up/down palette colours. Only the bottom panel has X labels.
Volume has an independent linear scale from zero to the maximum observed V,
with an SI maximum label (`12.3k`, `4.5M`); price retains its configured Y scale.

`echarts.ToECharts` returns `*charts.Kline`. Web candles use ordered category
slots labelled by UTC timestamps (so calendar gaps are compressed on web).
With volume enabled it adds a lower grid, matching category axis and a volume
bar series, preserves missing values as null, and links axis pointers and
inside data zoom across both X axes. The default axis tooltip uses price-first
series order followed by volume, without a JavaScript formatter. Any caller-added
data zoom must also target `[]int{0, 1}`. Both grids share fixed margins.

From a [repository checkout](https://github.com/NimbleMarkets/ntcharts/tree/v2.11.0/examples/ohlc-volume),
run `go run ./examples/ohlc-volume -html /tmp/ohlc-volume.html` for a self-contained
sample with weekend gaps, terminal rendering and optional HTML export.

## Status

| Chart type            | `Build()` (terminal)                                              | `echarts.ToECharts()` (web) |
| ---------------------- | ------------------------------------------------------------------ | :------------------: |
| `ChartTypeBar`         | stacked, horizontal, range and categorical bar/line combo | grouped, stacked, horizontal, range and categorical bar/line combo |
| `ChartTypeTimeSeries`  | full                                                                | full |
| `ChartTypeLine`        | full — connected braille lines on `*linechart.Model`                  | numeric and categorical X |
| `ChartTypeScatter`     | full                                                                | numeric and categorical X |
| `ChartTypeHeatmap`     | matrix and sparse cells, continuous and stepped colours | matrix and sparse cells, continuous and stepped colours |
| `ChartTypeStreamline`  | scaffold                                                            | scaffold |
| `ChartTypeSparkline`   | full                                                                | scaffold |
| `ChartTypeOHLC`        | full — candlesticks; optional volume panel on `*OHLCModel`          | full — candlesticks and optional volume grid |
| `ChartTypeCanvas`      | scaffold                                                            | scaffold |

Scaffolded chart types return a clear `not yet implemented` error today.

Ordinary multi-series `ChartTypeBar` is stacked-only in the terminal because `barchart.Model` has no
grouped/side-by-side rendering mode: a `Spec` with more than one `Series` must
set `Options.Stacked = true`, or `Build` returns an error instead of silently
stacking series a caller may have expected to be grouped side by side.
Both surfaces draw horizontal bars in input order from top to bottom with
`Options.Orientation = OrientationHorizontal`. Keep category labels and
the category title on `XAxis`, and value bounds and the value title on
`YAxis`. The web adapter moves these settings with the axes. It groups
series by default and stacks them when `Options.Stacked` is true.

For **range bars**, set `DataPoint.Y0` to the start and `Y` to the end.
Both surfaces draw descending spans and spans that cross zero. A point without
`Y0` starts at zero, useful for waterfall totals. Use horizontal orientation
for a Gantt chart. Set `StartSymbol` and `EndSymbol` for connected dots, or
supply `Low` and `High` for whiskers and `Mid` for a median. Multiple ranges
in one category appear side by side. For a calendar schedule, supply Unix
milliseconds for both endpoints and set
`YAxis.Format = spec.Format{Kind: "time", Layout: "Jan 02"}`. The web adapter
uses UTC for both range and time-series axes, keeping calendar ticks aligned
with endpoint labels across time zones. Unpinned bounds leave room for endpoint
labels, symbols and whiskers. Explicit bounds take precedence.

The terminal builds a `*spec.RangeBarModel`. The web adapter returns a
`*charts.Bar` with custom series. Use its `Render` method to emit the
JavaScript drawing function, as in `ExampleToECharts_rangeBar`.
A modular Apache ECharts build must include the custom series renderer.

`ChartTypeOHLC` is built on `timeserieslinechart.Model` the same way
`ChartTypeTimeSeries` is: `buildOHLC` pushes `open`/`high`/`low`/`close`
data sets keyed by each `OHLCPoint`'s parsed time and draws candles with
`(*timeserieslinechart.Model).DrawCandleWithOpts`, so candles render at
**time-scaled X positions across the full graph width** — the same axis
machinery (including labeled axes via `XAxis.Format` / `YAxis.Format`) as
the timeseries surface. Candles are coloured by `Theme.Palette[0]` (up,
close >= open) / `Theme.Palette[1]` (down), defaulting to `#26a69a` /
`#ef5350` when the palette does not set those slots. `YAxis.Min` / `YAxis.Max`
follow the same one-sided pin rule as the line/scatter/timeseries surfaces
(see "One-sided Y-axis pins" below). Candle body width is chosen
automatically from chart density (`autoCandleWidth`): roughly an equal share
of the graph width per candle, clamped so time-scaled neighbours on
irregular calendars never overlap, forced odd, and capped at 7 columns so
sparse charts still read as individual candles. `Options.CandleStyle` selects
the rendering style: `""` or `CandleStyleLine` renders box-drawing line runes
(the default), `CandleStyleBlock` renders solid block bodies; unknown values
are a `Build` error. Edge candles (those whose true time position would run
their body into the axis or past the chart edge) are shifted inward (inset)
up to half a body width so their whole body renders; nothing is clipped.
There is no dropping of points for density —
a `Spec` with more OHLC points than comfortably fit overdraws densely, exactly
like any other dense timeseries, rather than discarding older candles.
OHLC requires exactly one series; additional series return a `Build` error.
`Series.Color` is ignored for OHLC because colours encode up/down direction.

Line, scatter, timeseries, and OHLC builders return an error when the requested
dimensions leave no drawable columns or rows after allocating axes and labels.
Singleton time ranges (including timestamps within the same millisecond) are
widened by twelve hours on each side so their points remain visible.

### Surface fidelity matrix

Not every `Spec` option is honoured identically (or at all) by both surfaces.
This table reflects the current, real behaviour of `Build()` (terminal) and
`ToECharts()` (web) — consult it before assuming an option "just works" on
both:

| Spec option | Terminal (`Build`) | Web (`ToECharts`) |
| --- | --- | --- |
| `Options.Stacked` (ordinary bar) | honoured — required (else error) when a bar `Spec` has more than one `Series` | honoured — grouped by default |
| `Options.Orientation` (bar) | honoured via `barchart.WithHorizontalBars()` | honoured — category order runs top to bottom for horizontal bars |
| `XAxis.Scale` / `YAxis.Scale` = `"log"` | honoured — Y for line, scatter, timeseries, ohlc; X for line, scatter. A `Build` error for X on timeseries/ohlc (time axis), for either axis on bar, heatmap, sparkline, and for any value or pin `<= 0` — see "Logarithmic axes" below | honoured for numeric axes on line and scatter charts; range bars reject log scales, other web charts retain their existing linear or category scales |
| `YAxis.Min` / `YAxis.Max`, one-sided (line, scatter, timeseries, ohlc) | honoured — see "One-sided Y-axis pins" below | honoured — ECharts auto-scales the unset bound natively |
| `Y2Axis` / `Series.YAxis = "right"` (line, scatter, timeseries) | honoured — a right-hand Y axis with the same pin, log and format rules as `YAxis`; its labels take the first right-hand series' colour; a `Build` error on bar, ohlc, heatmap, sparkline — see "Dual Y axes" below | honoured for line, scatter and timeseries; timeseries ignore `Scale`; bar charts require a categorical combo to use a second axis |
| `Series.Type = "bar"` in a timeseries | mixed bar/line time series return an error | overlaid as real bars on the axis its `y_axis` names — **no longer given its own axis implicitly** (v2.8.0); set `y_axis: "right"` and a `y2_axis` for the old look |
| `Theme.Palette[0]` / `[1]` (ohlc) | honoured — slot 0 = up candles, slot 1 = down candles; defaults `#26a69a` / `#ef5350` when unset | honoured — the same up/down slots colour candles and volume bars |
| `Show` / `ShowLabels` on axes | controls axis and tick visibility on supported charts | honoured on the configured axes, including the bottom time axis with OHLC volume |
| `YAxis.Reverse` / `Y2Axis.Reverse` | reverses linear Y axes on line, scatter and timeseries charts | inverts each configured value axis independently |
| `XAxis.TickLabels` (bar, combo, categorical line/scatter) | honoured — `TickLabels[i]` is drawn under category `i` in place of `Labels[i]`; an empty entry draws nothing and the label before it may run on across it | honoured for bars, combos and categorical line/scatter; the formatter leaves category names intact for tooltips |
| `Options.ShowValues` (bar) | honoured — each bar's total is printed past its end, formatted by `YAxis.Format` (or compactly, e.g. `1.8k`, when that is unset); an unpinned range is widened to make room; a value that does not fit is left out | honoured for individual bars, stack totals and range endpoints using `YAxis.Format` |
| `Series.Symbol` (scatter, categorical scatter) | honoured — one single-width rune, default `•`; anything else fails `Validate` | **ignored** |
| `Options.ZeroLine` (line, scatter, categorical line/scatter) | honoured — a dashed line at Y = 0 when the linear Y range crosses zero | honoured on the primary linear value axis |
| `Spec.References` | plot rules and category targets on supported models | plot rules and category targets on Cartesian charts except heatmaps |
| `Options.NiceTicks` (line, scatter, timeseries, ohlc, combo, categorical line/scatter) | honoured — linear value axes are labelled at round values and the Y range is widened to whole ticks, pinned bounds included, refitting on `Resize` (native `*linechart.Model` and single-pane OHLC still require rebuilding or redrawing marks on resize); log, time and category axes keep their own labels | **ignored** — ECharts picks its own round ticks |
| `Options.LegendPosition` | the host draws the legend | `top` and `bottom` position a visible legend; `none` overrides `ShowLegend`; `series-end` uses default placement |
| `Options.CandleStyle` (ohlc) | honoured — `""` or `CandleStyleLine` renders box-drawing line runes, `CandleStyleBlock` renders solid block bodies; unknown values error | **ignored** — terminal-only; ECharts renders native candlesticks |
| `Series.OHLC` count vs. chart width (ohlc) | candles render at time-scaled X positions across the full graph width with an automatically chosen, density-based body width (odd, capped at 7); dense series overdraw rather than dropping points | ordered category slots; ECharts chooses candle widths |
| `YAxis.Min` / `YAxis.Max` (ordinary bar) | forwarded to `barchart.WithMinValue()` / `WithMaxValue()`; positive minima clamp to zero; a lone pin leaves the other bound auto-scaled by the model; explicit `Min > Max` is a `Build` error | honoured on the value axis, including horizontal bars |
| `YAxis.Min` (sparkline) | **ignored** — `sparkline.Model` has no Y-minimum concept, only `WithMaxValue` | N/A — `ToECharts()` is scaffold-only |
| `YAxis.Max` (sparkline) | honoured via `sparkline.WithMaxValue()` when set; otherwise auto-scales | N/A — `ToECharts()` is scaffold-only |
| `Data.Series` (sparkline) | **requires exactly one** — multiple series error (like grouped bars) | N/A — `ToECharts()` is scaffold-only |
| `XAxis.Format` / `YAxis.Format` (line, scatter) | honoured via `XLabelFormatter` / `YLabelFormatter` | number, currency, percent and SI on numeric axes; time formats return an error |
| `XAxis.Format` (timeseries) | honoured only when `Kind == "time"`; other kinds are intentionally ignored (the X axis is time-valued) | `Layout` is translated and applied unconditionally as the ECharts time-axis label template (`Kind` is not checked) |
| `YAxis.Format` / `Y2Axis.Format` (timeseries) | honoured via `YLabelFormatter` | supports independent number, currency, percent and SI labels on each axis. Time formatting on a value axis returns an error. |
| `Theme.Gradient` (heatmap) | honoured — interpolated colour scale | honoured — continuous interpolation or one colour per class |
| `Heat.MinValue` / `Heat.MaxValue` | honoured independently; an unset bound is derived from the selected cells/matrix; inverted effective ranges error | same for continuous scales; both surfaces ignore pins when `Breaks` is set |
| `Heat.Matrix` / `Heat.Cells` | matrix rows are Y indices and columns are X indices; a nonempty matrix takes precedence over cells | same ordering and precedence; row zero at the top |
| `Heat.Breaks` | ascending thresholds, equality enters the higher class | same thresholds and colours via a piecewise visual map |
| `Data.XAxisData` (bar, line, scatter, timeseries) | resolves omitted point X values; explicit point X takes precedence | honoured for bar, line, scatter and timeseries |
| `Data.Series` / `Series.Color` (ohlc) | exactly one series required; `Series.Color` ignored in favour of up/down palette slots | exactly one series; up/down palette slots match terminal |
| `Theme.Palette` (bar, line, scatter, timeseries, sparkline) | fallback for series without `Series.Color` | honoured for bar, line, scatter and timeseries |
| `XAxis.Format` / `YAxis.Format` (ordinary bar, heatmap, sparkline) | **ignored** | **ignored** for bar and heatmap; sparkline is scaffold-only |
| `XAxis.Labels` | honoured for bar, categorical line/scatter, Combo, and heatmap; **ignored** by numeric/time builders | honoured for bar, combo, heatmap and categorical line/scatter; **ignored** for timeseries |
| `YAxis.Min` / `YAxis.Max` (heatmap) | **ignored** — use `Heat.MinValue` / `Heat.MaxValue` for the colour domain | same |
| `DataPoint.Size` | **ignored** everywhere — accepted by the schema, drawn as fixed-size markers on every surface | **ignored** everywhere |
| `XAxis.Title` / `YAxis.Title` / `Y2Axis.Title` | **ignored** — no current ntcharts terminal model surfaces an axis title | honoured on the configured axes; OHLC with volume puts the time title on the bottom grid |
| `YAxis.Labels` (heatmap rows) | honoured — drawn left of the plot, first label on the top row; other chart types ignore it | honoured — row labels read from top to bottom |
| `Title` / `Subtitle` | **ignored** — the terminal models draw no title; the host TUI is expected to place one (e.g. flint-tui's status line) | honoured — ECharts title/subtitle |
| `Options.ShowLegend` / `Options.ShowGrid` | **ignored** — no terminal model draws a legend or background grid | honoured |
| `Theme.Background` / `Theme.Foreground` | **ignored** — the terminal inherits the host's colours; only `Theme.Palette` (series colours) and `Theme.Gradient` (heatmap) are read | `Background` honoured as the canvas colour; `Foreground` ignored |
| `XAxis.Type` | line/scatter use ordered slots for `category` and numeric X otherwise; other builders infer the axis kind | same for line/scatter; ordinary vertical bars respect the declared type, horizontal bars use categories and timeseries use time |
| `Series.Type` | validated (empty or a known chart type), otherwise **ignored**; timeseries series all use braille lines | `"bar"` inside a `timeseries` spec overlays real bars (see the row above for which axis) |

Fields belonging to another chart family are ignored: `Heat` outside heatmaps,
`Series.OHLC` outside OHLC, `Series.Values` for OHLC, and `Data.Series` for
heatmaps. `Options.Orientation` / `Stacked` apply only to bars,
`Options.CandleStyle` only to OHLC, and `Theme.Gradient` only to heatmaps.
Sparklines ignore X coordinates and shared X data; OHLC uses each point's `T`.

#### One-sided Y-axis pins

`YAxis.Min` and `YAxis.Max` can be set independently. The rule, enforced the
same way by `buildLine`, `buildTimeSeries`, `buildScatter`, and `buildOHLC`:
**a lone `Min` or `Max` pins that bound; the other, unset bound is derived
from the series' actual Y data** (for `buildOHLC`, the observed high/low
across all `OHLCPoint`s). Setting both pins both bounds explicitly, and
setting neither leaves the chart fully auto-scaled. If the resulting
(effective) minimum exceeds the (effective) maximum — e.g. pinning `Min`
above the data's actual maximum — `Build` returns an error
(`spec: y_axis min %v exceeds max %v`) instead of silently constructing an
inverted range. `ToECharts()` achieves the equivalent one-sided behaviour
natively: an unset `opts.YAxis.Min`/`Max` (an `interface{}`, `omitempty`) is
left out of the JSON entirely, so ECharts auto-scales that side itself;
`ToECharts()` does not currently validate an inverted pin.

For these four terminal chart types, equal explicit `Min` and `Max` return
an error because they leave no drawable Y range. If a lone pin equals the
data-derived opposite bound, only the unpinned side expands by one unit.
Unpinned flat scatter/OHLC ranges expand by one unit on each side.

On a log Y axis (`YAxis.Scale = "log"`) the same rule holds, evaluated on
the real values: `Min` / `Max` are given in data units, a lone pin fixes that
bound while the other comes from the data, equal pins and an inverted range
are the same errors, and a pin `<= 0` is an error of its own. Only the
unpinned bound differs — it widens to a whole decade instead of sitting on
the data's extreme. See "Logarithmic axes" below.

`ChartTypeBar` pins each bound directly on the model (`barchart.WithMinValue`
/ `WithMaxValue`), so a lone pin leaves the other bound to the model's own
auto-scaling, which already tracks negative values below zero. Setting both
with `Min > Max` is the same `Build` error as above. A positive bar `Min`
clamps to zero because the native bar model always retains a zero baseline.

#### Logarithmic axes

`XAxis.Scale` and `YAxis.Scale` are `""` / `"linear"` (`ScaleLinear`, the
default) or `"log"` (`ScaleLog`, base 10). `Validate` rejects anything else.
Linear specs build exactly as they did before the field existed.

| Chart type | `y_axis.scale: "log"` | `x_axis.scale: "log"` |
| --- | --- | --- |
| line, scatter | honoured | honoured |
| timeseries, ohlc | honoured | `Build` error — the X axis is time |
| bar, heatmap, sparkline | `Build` error | `Build` error |

Bar, heatmap, and sparkline charts have no way to draw a log axis, so `Build`
refuses rather than drawing a linear chart under a spec that asked for log.

- **Values must be positive.** Any value `<= 0` (or NaN / infinite) on a log
  axis is a `Build` error naming it, e.g. `spec: y_axis scale "log" requires
  positive finite values; series "a" point 3 has y = 0`. That covers every
  point's Y, each OHLC open/high/low/close, a pinned `YAxis.Min` / `Max`, and
  on a log X axis every resolved X — including the index fallback, whose
  first point is X = 0. Nothing is clamped, skipped, or substituted.
- **Range.** An unpinned bound widens to a whole decade
  (`floor(log10(min))` … `ceil(log10(max))`), so the axis ends on powers of
  ten; a pinned bound is used exactly. When that leaves no range (all values
  on one power of ten), each unpinned bound moves out one more decade. Numeric X accepts `XAxis.Min` and `XAxis.Max` in data units.
- **Labels.** `Format` applies to the value as on a linear axis, so
  currency, SI, percent, and number formats work unchanged. With no
  `Format`, labels are three significant digits with trailing zeros dropped
  and a k/M/G/T suffix from 1000 up (`1`, `2.5`, `0.001`, `1k`, `3.16M`),
  falling back to exponent notation below 0.0001 and from 1e15; the charts'
  own default, a whole number, would label every tick below 1 as `0`.
- **Ticks** sit on powers of ten, on the row or column where each one
  falls, whatever the chart's size. Labels keep the models' usual minimum
  spacing (two rows; two columns for line and scatter), so when decades are
  closer than that every second (third, ...) one is labelled. When a range
  holds fewer than three powers of ten, 2× and 5× are added where they fit,
  and a range too narrow for two round values falls back to evenly spaced
  labels. A pinned bound that is not itself a round value is not labelled.
- **How it is drawn.** `Build` sets the chart model's own scale
  (`linechart.ScaleLog`), so the returned model's ranges (`ViewMinY()`,
  `MaxX()`, …) are in data units and its zoom and pan work in decades.
  `ChartTypeLine` joins each series' points with braille lines in input
  order, using the same scale mapping as scatter. Single points draw as
  braille dots; separate series are never joined.

See `ExampleBuild_logScale` in [`example_test.go`](./example_test.go).

#### Dual Y axes

Line, scatter and timeseries charts can carry a second, right-hand Y axis.
`y2_axis` describes it with the same fields and rules as `y_axis` (one-sided
pins, log scale, label format, title; which surface honours each field is in
the fidelity table above), and a series selects it with `y_axis: "right"`
(`""` or `"left"` is the main axis). A right-hand series
without `y2_axis` fails `Validate`; `y2_axis` on another chart type fails
`Build`. The two axes may use different scales. On the terminal the right
axis's view follows the left one when zooming or panning (it has no view of
its own — see `linechart.Axis`), and its labels take the colour of the first
right-hand series.

```json
{
  "type": "timeseries", "width": 60, "height": 12,
  "y_axis":  {"min": 0, "max": 1},
  "y2_axis": {"min": 5, "max": 20, "title": "Temperature"},
  "data": {"series": [
    {"name": "load", "values": [{"x": "2026-01-01T00:00:00Z", "y": 0.2}, {"x": "2026-01-01T01:00:00Z", "y": 0.5}]},
    {"name": "temp", "y_axis": "right",
     "values": [{"x": "2026-01-01T00:00:00Z", "y": 8}, {"x": "2026-01-01T01:00:00Z", "y": 9}]}
  ]}
}
```

See `ExampleBuild_dualAxes` in [`example_test.go`](./example_test.go). On the
web, `ToECharts` extends the chart with a right-positioned axis and puts
right-hand series (lines or bars) on it.

## Layout

```
spec/
├── spec.go              Spec, XAxis, YAxis, Format, Data, Series, DataPoint,
│                         HeatData, OHLCPoint, Options, Theme, Validate
├── helpers.go            X-value coercion (exported PointX / PointTime; pointFloat / pointString)
├── format.go              FormatValue + Format.labelFormatter (number/percent/currency/si/time)
├── scale.go               log axis scale: supported chart types, value errors, decade ranges, default labels
├── gradient.go            Theme.Gradient hex-stop interpolation for heatmap colour scales
├── build.go               Build(s) -> ntcharts terminal model (includes buildOHLC, on timeserieslinechart.Model;
│                         exported DeriveBarLabels shared with the web surface)
├── example_test.go        runnable examples (bar, line, log scale, scatter, timeseries, heatmap, ohlc)
├── README.md              this file
└── echarts/               separate module github.com/NimbleMarkets/ntcharts/spec/echarts/v2
    ├── go.mod
    ├── echarts.go         echarts.ToECharts(s) -> go-echarts/v2 chart
    └── example_test.go    ExampleToECharts, ExampleToECharts_timeSeries
```

## Schema v1 overview

- **`XAxis` / `YAxis`** describe each axis: `Title`, `Labels`, `Format`
  (label formatting), and `Scale` (`""` / `"linear"`, or `"log"` for a
  base-10 logarithmic axis — see "Logarithmic axes" above for which chart
  types honour it). `XAxis.Type` is `XAxisCategory`, `XAxisTime`, or
  `XAxisValue` (inferred from chart type when empty). `YAxis` adds
  `Min`/`Max` to pin the range: a lone `Min` or `Max` pins that bound while
  the other is data-derived, both pin an explicit range, and neither leaves
  the chart fully auto-scaled — see "One-sided Y-axis pins" above for the
  full rule and its edge cases. `Y2Axis` (a pointer; nil means one axis)
  describes an optional right-hand Y axis, and `Series.YAxis` (`""`,
  `"left"`, `"right"`) selects it — see "Dual Y axes" above. `XAxis.Labels` and `YAxis.Labels` name the
  columns and rows of a heatmap; see the heatmap notes below.
- **`Format`** describes how axis labels (and `FormatValue`) render a
  `float64`. `Kind` selects the family:
  - `""` / `"number"` — plain numeric formatting, `Precision` decimals.
  - `"percent"` — multiplies the value by 100 and appends `"%"`.
  - `"currency"` — prefixes `Currency` (default `"$"`).
  - `"si"` — abbreviates magnitude with a k/M/G/T suffix.
  - `"time"` — treats the value as **milliseconds since the Unix epoch** and
    renders it with the Go time layout in `Layout` (default `"2006-01-02"`).
    Note: chart-internal axis values for timeseries charts are
    **seconds**-since-epoch, not milliseconds; the timeseries axis
    formatters convert between the two internally, so `FormatValue` callers
    always pass milliseconds.
  - `line` and `scatter` charts with a `Kind: "time"` X-axis `Format` expect
    `DataPoint.X` (or the resolved numeric X) to be **milliseconds since the
    Unix epoch** — the same convention `FormatValue` uses for `"time"`.
- **`XAxis.TickLabels`** replaces the text drawn under each category of a
  bar chart or a categorical line/scatter chart without changing the
  categories: `TickLabels[i]` is drawn for `Labels[i]`, and missing or empty
  entries draw nothing. A bar keeps its category for hit-testing. A label may run on across the empty slots after it,
  so an ordered axis can be labelled every few categories
  (`"0"`, `""`, `""`, `"20"`, …) with each label whole.
- **`Spec.References`** adds rules to bar, line, scatter, time series and
  OHLC charts on the web. Terminal combos apply value references to the bar axis
  and omit target labels that exceed their category width. Terminal OHLC
  charts draw references in the price panel. For example, `spec.Reference{Value: 80, Label: "Goal"}`
  marks 80 on the primary value axis. Add `Category: "West"` to draw a short
  target marker on West alone. A horizontal bar chart moves the rule with
  its value axis. For a domain rule, set `Axis: spec.ReferenceAxisX` and
  supply a numeric value, a category name in `Category`, or Unix milliseconds
  for time series. OHLC timestamps must match a candle. Unknown categories
  and nonpositive log coordinates are skipped. The adapter appends an unnamed
  scatter series so legend toggles leave the rules visible. Modular ECharts
  builds need scatter, markLine and markPoint support for these annotations.
- **`Options.ShowValues`** prints each bar's value at its end. Web charts
  label each grouped bar, the end of each range and the net total of each
  stack. With no format set, both surfaces round to three significant digits
  and compact large values such as `1.8k`. Unnamed all-zero spacer categories
  have no label. A total belongs to the outermost segment of its sign. Legend toggles
  can hide that segment and its label. Totals use the full input data.
  In the terminal, a value with
  no room is left out: above a vertical bar that means one wider than the
  bar and its gap, or one that would touch the value before it on the same
  row, so on a
  chart of many narrow bars the longest numbers can be the ones missing. A
  category with no name whose values are all zero is a spacer between
  groups and prints nothing; any other zero bar prints `0`.
- **`Options.ZeroLine`** draws a dashed line at Y = 0 when the Y range
  crosses zero. **`Options.NiceTicks`** labels linear value axes at round
  values (1, 2 or 5 times a power of ten, or 25 times one) and widens the Y
  range to start and end on one, retaining the un-widened Y bounds so `Resize`
  refits the range (native `*linechart.Model` and single-pane OHLC charts still
  require rebuilding or redrawing marks after `Resize`). A range with no usable
  round stride, such as one that overflows `float64`, is labelled at its ends
  and left as it is.
- **`Series.Symbol`** is the single-width rune a scatter series draws its
  points with (default `•`), so series can be told apart without colour.
- **`Options.LegendPosition`** guides a terminal host that draws a legend.
  On the web, `"top"` and `"bottom"` position the legend when `ShowLegend`
  is true. `"none"` hides it. `"series-end"` uses default web placement.
- **`Data.Series`** is the ordered list of named series; `Data.XAxisData` is
  an optional shared X value list so per-point `DataPoint.X` can be omitted.
- **`DataPoint.Size`** is accepted in the schema (a scatter point weight) but
  ignored by every current surface — terminal and ECharts both draw
  fixed-size markers today.
- **`Series.OHLC`** ([]OHLCPoint) is required by `Validate()` for
  `ChartTypeOHLC`. `Build()` renders it as time-scaled candlesticks on a
  `*timeserieslinechart.Model` (see `buildOHLC` in `build.go` and the
  `ChartTypeOHLC` notes above); `ToECharts()` returns `*charts.Kline`.
- **`Heat`** (`*HeatData`) holds heatmap data as either a sparse `Cells`
  list (`{X, Y, Z}` triples) or a dense row-major `Matrix`; `MinValue`/
  `MaxValue` independently pin the colour-scale domain (data-derived when nil).
  A nonempty matrix takes precedence over cells; `Matrix[y][x]` corresponds
  to a cell at `(x, y)`. Cell indices are whole, non-negative numbers
  (`Build` rejects a negative one); each cell is drawn as a filled block, and
  the blocks tile the plot. Row `Y=0` is the **first row, drawn at the top**,
  and `y_axis.labels[0]` names it, as in flint's own heatmaps; `x_axis.labels[i]`
  names column `X=i`, counting from the left. Row labels sit right-aligned in a
  margin left of the plot, centred on their rows; column labels sit under the
  plot, each at the left edge of its column. A label that would land on a row
  already labelled, or run into the previous column label, is left out. The
  plot grows to cover the labels, so a label with no cells is an empty row or
  column. With no labels, no margin or label row is reserved and the cells
  fill the whole chart.
- **`Theme.Gradient`** is an ordered list of `"#rrggbb"` hex stops
  interpolated into a colour scale for heatmap rendering; empty falls back to
  the package's default grayscale scale.

## Quick start

```go
import (
    "github.com/NimbleMarkets/ntcharts/v2/barchart"
    "github.com/NimbleMarkets/ntcharts/v2/spec"

    // Web surface only — a separate module, so terminal programs can skip it:
    //   go get github.com/NimbleMarkets/ntcharts/spec/echarts/v2
    "github.com/NimbleMarkets/ntcharts/spec/echarts/v2"
)

s := spec.Spec{
    Type:   spec.ChartTypeBar,
    Title:  "Quarterly Revenue",
    Width:  60,
    Height: 20,
    XAxis: spec.XAxis{
        Type:   spec.XAxisCategory,
        Labels: []string{"Q1", "Q2", "Q3", "Q4"},
    },
    Data: spec.Data{
        Series: []spec.Series{{
            Name:   "Revenue",
            Color:  "#22aadd",
            Values: []spec.DataPoint{{Y: 120}, {Y: 180}, {Y: 95}, {Y: 210}},
        }},
    },
    Options: spec.Options{ShowLegend: true, ShowGrid: true},
}

// Terminal
term, err := spec.Build(s)
if err != nil { /* ... */ }
bc := term.(*barchart.Model)
_ = bc.View()

// Web
web, err := echarts.ToECharts(s)
if err != nil { /* ... */ }
// web is *charts.Bar — call web.Render(w) to produce HTML
```

Ordinary multi-series bar charts must set `Options.Stacked = true` (see Status above);
without it, `Build` returns an error rather than silently stacking series.

For line, scatter, and heatmap examples see `ExampleBuild_line`,
`ExampleBuild_scatter`, and `ExampleBuild_heatmap` in
[`example_test.go`](./example_test.go). For a time-series example see
`ExampleBuild_timeSeries`. For candlesticks see `ExampleBuild_ohlc`. For a
logarithmic axis see `ExampleBuild_logScale`.

Time-series specs can also mix line and bar series by setting
`spec.Series.Type` per series. In terminal rendering, bar series are drawn as
braille lines just like the other series. In ECharts rendering, `Type: "bar"`
series are overlaid as real bars. Either kind of series goes on the right-hand
axis with `YAxis: spec.YAxisRight` and a `Y2Axis` (see "Dual Y axes" above).
See [the time-series combo example](https://github.com/NimbleMarkets/ntcharts/tree/v2.11.0/examples/combo-timeseries-bar) for a complete example.

## Running the tests

From the repository root:

```sh
# Build just this package
go build ./spec/

# Vet + run the runnable examples (ExampleBuild_bar, ExampleBuild_line,
# ExampleBuild_logScale, ExampleBuild_scatter, ExampleBuild_timeSeries,
# ExampleBuild_heatmap, ExampleBuild_ohlc, ExampleBuild_dualAxes)
go vet ./spec/
go test ./spec/

# The web surface is its own module
(cd spec/echarts && go vet ./... && go test ./...)

# Both together
task test-spec

# Verbose, with example output
go test -v ./spec/

# Run a single example
go test -v -run ExampleBuild_bar ./spec/
```

The examples use `// Output:` doc-test assertions and therefore verify the
concrete `Build(s)` model type (and, in `spec/echarts`, the `ToECharts()`
chart type). `ExampleBuild_heatmap` and `ExampleBuild_ohlc` show the concrete
type and a non-empty view as compact usage examples. Rendering tests inspect
heatmap cell colours and candle glyphs directly so ANSI styling does not hide
failures.

## Dependencies

The `spec` package itself adds no dependencies to the root module beyond the
ntcharts chart packages it builds. The web surface's dependency,
`github.com/go-echarts/go-echarts/v2`, belongs to the nested
`spec/echarts` module only; `task check-release` fails if it ever leaks into
the root module's dependency graph.

## Design notes

- **`Spec.Validate()`** catches the obvious mistakes (missing `Type`, zero
  dimensions, empty `Series`, invalid `Options.Orientation`, `Format.Kind`, or
  axis `Scale`, missing `Heat`/`OHLC` data for the chart types that require
  it). Both
  `Build` and `ToECharts` call it first.
- **Time values** in `DataPoint.X` accept `time.Time`, RFC 3339 strings, or
  numeric milliseconds since epoch — see `PointTime` in `helpers.go`, which
  is exported so every surface parses X values identically.
  Timeseries lines connect points in supplied order; producers should send
  chronological data. OHLC positions are determined by timestamp; candles
  sharing a column overdraw in supplied order.
- **Colours** prefer `Series.Color`, fall back to `Theme.Palette[i]`, then the
  surface default.
- **Terminal sizes are tiny for a browser**: `ToECharts()` scales sub-200
  `Width`/`Height` by 8×/16× when emitting an `Initialization` hint, so a
  60×20 terminal spec renders as roughly 480×320 px on the web.

## Extending

To add a new chart type:

1. Add the constant to `ChartType` in `spec.go` and `ChartType.IsKnown()`.
2. Add a `build<Kind>` branch in `Build()` (`build.go`).
3. Add a `toECharts<Kind>` branch in `ToECharts()` (`echarts/echarts.go`).
4. Add a runnable `Example` in `example_test.go` (and `echarts/example_test.go`).
5. Update the status table above.

## Categorical bar/line combo

The canonical combo uses the existing `bar` family and per-series overrides;
there is no new chart type. It has exactly one left-axis bar series and one
right-axis line series, an explicit ordered category list, and `y2_axis`:

```json
{
  "type": "bar", "width": 60, "height": 16,
  "x_axis": {"type": "category", "labels": ["Jan", "Feb", "Mar"]},
  "y_axis": {"format": {"kind": "currency"}},
  "y2_axis": {"format": {"kind": "percent"}},
  "data": {"series": [
    {"name": "Profit", "type": "bar", "y_axis": "left",
     "values": [{"y": 120}, {"y": -40}, {"y": 180}]},
    {"name": "Margin", "type": "line", "y_axis": "right",
     "values": [{"x": "Jan", "y": 0.12}, {"x": "Mar", "y": 0.18}]}
  ]}
}
```

`Build` returns `*spec.ComboModel`, which embeds the existing `linechart.Model`
for axes, canvas, and `View()`. `Draw()` redraws the retained data; `Resize(w,h)`
and `Update(tea.WindowSizeMsg)` recompute category slots and redraw. Too-small
initial dimensions return an error; resizing below the axis margins clears the
canvas until it is large enough again. Panning/zooming and editing the embedded
model's ranges are not supported: rebuild the spec for new ranges or data.
`ToECharts` returns `*charts.Bar` with a real line overlay on Y axis index 1.

Category and missing-value rules are shared by both surfaces:

- `XAxis.Labels` defines category order. If absent, `Data.XAxisData` must supply
  unique string categories. Categories are never alphabetically sorted.
- A point's explicit string `X` selects its category. Otherwise shared
  `XAxisData[i]` selects it; otherwise the point uses `Labels[i]`.
- For sparse data, omit the missing point and give **every remaining point an
  explicit X**. Trailing positional omissions are also valid. Missing bars
  draw nothing; missing line values break the line. A singleton draws a dot.
  Zero is a real value. `DataPoint.Y` is a float, so JSON `null` is **not** a
  missing-value sentinel; compilers must omit such points instead. NaN and
  infinity are rejected. The web output uses null slots for omitted values.
- Duplicate labels, duplicate points within a series/category, unknown
  categories, and excess positional points return errors.

The left range automatically includes zero and all bar values. Negative bars
extend below the zero baseline. Each Y axis resolves its own range, pins, and
format; left pins must include zero. Equal or inverted pinned ranges fail.
Data outside pinned ranges is clipped. The line is drawn after the bars at the
same category centers. Terminal bars use whole cells; dense categories may
share cells, and labels are truncated or skipped to avoid overlap. Resize or
aggregate upstream when there are more categories than available columns.

Series colors prefer `Series.Color`, then `Theme.Palette` in input series order,
then blue bars (`#63b3ed`) and orange lines (`#f6ad55`). Y labels use the
corresponding series colors. Number, currency, percent and SI formats work on
both surfaces. Time-valued Y formatting is unsupported by the web combo adapter
and returns an error. Terminal titles, legend, background and grid options are
not rendered; callers can add their own title/legend around `View()`.

This first scope rejects stacking, horizontal bars, logarithmic scales, extra
series, swapped axis assignments, and other series mixtures. Pure single-type
charts retain their existing builders. The ECharts adapter retains its existing
time-series bar-overlay support; the terminal explicitly rejects those mixed
time-series specs instead of silently drawing bars as lines.

Run the [categorical combo example](https://github.com/NimbleMarkets/ntcharts/tree/v2.11.0/examples/combo-categorical) from the repository root.

```sh
go run ./examples/combo-categorical -width 72 -height 18
go run ./examples/combo-categorical -html /tmp/combo.html
```

For Flint's `Combo Chart`, the compiler should resolve the category field,
bar measure and `chartProperties.lineField` into this explicit spec. Inferring
a second numeric measure and falling back to an ordinary one-series bar spec
when none exists belong in flint-ntcharts. Emit explicit X on sparse points,
provide unique ordered categories (aggregate duplicate rows upstream), and
handle `*spec.ComboModel` as the terminal result. No custom extension is needed.


## Heatmap colour scales

`ToECharts` returns a `*charts.HeatMap`. Both surfaces use `Matrix[y][x]`
when a matrix is present. Otherwise supply sparse `Cells` with non-negative
integer column and row indices. Missing cells stay blank. The web adapter
limits sparse indices to values below 1,048,576 because each axis needs a
label slot for every index up to the largest one.

Without breaks, `Heat.MinValue` and `Heat.MaxValue` independently pin the
colour domain. The terminal samples the gradient into a palette and the web
renderer interpolates continuously. Set `Options.ShowLegend` to display the
web colour key.

For discrete classes, supply strictly increasing `Heat.Breaks`. For example,
`[0, 10]` gives three classes: below zero, zero up to but excluding ten,
and ten or above. Both renderers sample one colour per class from
`Theme.Gradient` or the default heatmap palette. Supply exactly one stop
per class for exact colours. The web output retains the original cell
values and uses ECharts pieces with inclusive lower and exclusive upper
bounds.

## Categorical line and scatter axes

Set `x_axis.type` to `"category"` to build a `*spec.CategoricalModel` for a line
or scatter spec. It embeds `linechart.Model` and retains its data for redraws on
`Resize` and `WindowSizeMsg`. Numeric chart return types are unchanged. Category
pan/zoom is disabled; Y axes support existing ranges, formats, and log scales.
Categorical X log scales return an error.

```json
{
  "type": "line", "width": 60, "height": 16,
  "x_axis": {"type": "category", "labels": ["Before", "Middle", "After"]},
  "data": {"series": [{"name": "Score", "values": [
    {"x": "Before", "y": 10}, {"x": "After", "y": 30}
  ]}]}
}
```

`XAxis.Labels` specifies slot order, including empty categories. If absent,
`Data.XAxisData` supplies ordered string labels; otherwise string point X values
are collected in first-appearance order across series. Without a point X, its
index selects a declared category (or shared X data). Duplicate labels, unknown
categories, nonstring category X, and nonfinite Y values are rejected.

Line points are sorted into category order. Omit a point to represent missing
data: its slot remains and the line does not connect across that slot. A line
series accepts at most one observation per category; scatter accepts repeated
observations. Labels truncate or skip when crowded without shifting marks.
The slot and label helpers are shared with the categorical Combo renderer.

On the web, `ToECharts` returns `*charts.Line` or `*charts.Scatter`. A missing
line slot becomes an explicit null with `connectNulls: false`. Scatter
observations use category indices, so two points with the same X keep both
Y values. `XAxis.Reverse` flips the display order while tick labels stay
with their categories.

For numeric X, both web charts use coordinate pairs in input order.
`PointX` resolves an explicit X before shared X data, with a zero-based
index fallback for missing or nonnumeric X. Use `ChartTypeTimeSeries` for
calendar time. Numeric axes accept pins, reversal, and independent scales
on the left and right. Log axes require positive finite values and pins
and cannot be reversed. ECharts chooses unpinned bounds and tick spacing.
Web charts use native markers and ignore terminal rune symbols, point sizes,
reference rules and `Options.ZeroLine`.

## Selectable marks

`BuildInteractive(s)` opts into interaction for bar, scatter (numeric or categorical),
line (numeric or categorical), time series and heatmap specs. Bars include
range charts and categorical combos. Call `Model()` to inspect the current
terminal model and its axis geometry without building a second chart. It has
the same concrete type as the result of `Build(s)`. Treat it as read-only
and fetch it again after a redraw or resize.

Attach `mark: {"id":"observation-1","fields":{"Country":"Japan","Sales":42}}`
to a `DataPoint` or `HeatCell`. IDs must be nonempty and unique within the chart.
Fields are arbitrary JSON values supplied by the producer, copied into inspection
and selection events. Aggregate marks should describe their aggregate. The model
never guesses source field names. With no metadata it provides positional IDs and
coordinate fields; these IDs are not stable across data reorderings. If any mark
has metadata, points without it are treated as synthetic/noninteractive slots.

The pointer model provides:

- `Update(msg) tea.Cmd`: arrows/Tab inspect; Home/End jump; Enter/Space toggle
  selection; Escape clears. Deliver the returned command's message to your host.
- `InspectionMsg` and `SelectionMsg`: independent snapshots, carrying IDs and
  field values. Selection messages contain the entire selection in chart order.
- `Inspect(id)`, `Highlight(ids...)`, `Clear()`: direct host operations. Highlight
  replaces selection atomically and rejects unknown IDs. Direct operations return
  events; they do not dispatch messages or invoke callbacks themselves.
- `Focused()`, `Marks()`, `Selection()`: independent state snapshots.
- `HitTest(canvas.Point)`: all observations at a chart-local terminal cell;
  repeated left clicks cycle overlapping observations. Hosts must subtract their
  pane's screen offset before forwarding mouse messages.
- `Resize(w,h) error`: recompute drawing/hit geometry, retain selection and focus.
  A rejected size leaves the previous view intact.

Selected marks use yellow and focused marks use cyan; other marks become faint.
ASCII badges remain visible without color: `>` means focused, `*` means selected,
and `@` means both. Badges occupy one painted cell per active mark. Clear restores authored styling without clearing keyboard focus.
Selection is mark-level; a cell shared by several scatter marks is emphasized when
any of its marks is selected. All observations remain keyboard-addressable, including
zero-height bars and points clipped by axis limits, which have no mouse hit region.
Terminal cells cannot distinguish sub-cell bar segment boundaries; picking follows
paint order. JSON fields are data only, not executable interaction handlers.

This is a terminal interaction API, not an implementation of Flint's full browser
interaction language. Applications coordinate linked charts by reading field values
from events and calling `Highlight` on matching IDs in another chart.
