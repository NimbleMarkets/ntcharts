# CHANGELOG

## v2.13.0 (2027-01-01)

 * fix(shaders): Show the Julia shader in browsers. It named a variable `smooth`, which WGSL reserves, so Chrome refused to compile it.
 * build: Require Go 1.27 in every module. Update to Bubble Tea v2.4.2, Lip Gloss v2.1.2 and, for the shaders example, wgpu v0.35.15.
 * build(wasm): Build the TinyGo demo with Go 1.27. The workspace replaces Ultraviolet with a fork that TinyGo can compile; a TinyGo program that imports ntcharts needs the same `replace` in its `go.mod`.
 * fix(barchart): Narrow the gaps when automatically sized bars would not fit with them. A chart too short or narrow for its bars and their gaps drew no bars, labels or values at all; it now draws every bar while there is a cell for each. `BarGap` returns the gap as drawn, and the one asked for returns when the chart is resized.
 * fix(timeserieslinechart): Draw the data sets named after an empty one. `DrawDataSets` and `DrawBrailleDataSets` stopped at the first set without points, so the sets after it were missing from the chart.
 * fix(timeserieslinechart): Highlight the newest time with `SetColumnBackgroundStyle`. It colored the column one past the graph, so the newest candle got no highlight, or the right Y axis line got it.

## v2.12.0 (2026-12-20)

 * fix(spec): Preserve combo bar fills under targets and crossing lines. Omit target labels wider than their category.
 * fix(echarts): Use UTC for time-series and temporal range axes so calendar ticks align with endpoint labels across time zones.
 * fix(echarts): Render temporal Gantt bars with calendar ticks and translate Go month names, weekdays and two-digit years. Let unpinned range axes scale around labels, whiskers and dots.
 * fix(echarts): Skip unnamed all-zero group spacers and use compact default value labels for bars, stacks and ranges.
 * feat(spec): Expose the current chart through `InteractiveModel.Model()` and avoid building interactive charts twice.
 * feat(spec): Draw reference rules and category targets on terminal combos and reference rules on OHLC price panels.
 * feat(echarts): Format time-series tick labels independently on the left and right Y axes using number, currency, percent or SI formats. Time-series charts reject time formatting on the Y axes.
 * feat(echarts): Draw reference lines, category targets and zero lines. Show formatted bar values and net stack totals with `Options.ShowValues`.
 * feat(echarts): Render floating bars, waterfalls, Gantt charts, ranged dots and box plots with endpoint labels and summary whiskers.
 * feat(echarts): Export matrix and sparse heatmaps with top-down row labels, continuous colour scales, and stepped classes from `Heat.Breaks`.
 * fix(spec): Preserve exact heatmap colours when the gradient supplies one stop per class.
 * feat(echarts): Export numeric and categorical line and scatter charts with sparse line gaps, repeated scatter observations, dual Y axes, axis bounds, reversed axes, log scales and numeric label formats.
 * feat(echarts): Support stacked and horizontal bars, custom category ticks, axis and label visibility, reversed value axes, and legend placement.
 * docs: Show price scaling and Bubble Tea v2 resizing in runnable examples. Clarify bar direction, automatic widths, and range options.
 * docs: Ship runnable chart examples and short `go doc` snippets in the main module. Link to the repository for demos and assets in separate modules.

## v2.11.0 (2026-12-15)

 * feat(spec): Add range, floating-base, dumbbell, and summary-whisker bars (`DataPoint.Y0`, `Low`, `Mid`, `High`, `StartSymbol`, `EndSymbol`, `spec.IsRangeBar`, `*spec.RangeBarModel`) for vertical and horizontal Waterfall, Gantt, Ranged Dot, and Boxplot charts.
 * feat(spec): Add numeric X pins (`XAxis.Min`, `XAxis.Max`), linear axis reversal (`XAxis.Reverse`, `YAxis.Reverse`), axis and tick-label visibility (`Show`, `ShowLabels`), line vertex symbols (`Series.Symbol` on `ChartTypeLine`), `LegendSeriesEnd` (`"series-end"`), plot-wide and per-category reference rules/targets (`Spec.References`), and stepped heatmap colour classes (`HeatData.Breaks`).
 * feat(spec): Expand `spec.BuildInteractive` to support `ChartTypeLine` (numeric and categorical), `ChartTypeTimeSeries`, categorical `ComboModel`, and `RangeBarModel`, dimming unselected Braille series when marks are selected.

## v2.10.0 (2026-12-14)

 * feat(spec): Styling a host can ask for. Each option is off by default, and a spec that sets none of them draws as before:
   * `x_axis.tick_labels` replaces the text drawn under each category of a bar, combo or categorical line/scatter chart, without changing the categories; empty entries draw nothing, and a label may use the empty slots beside it. A bar keeps its category as its `Label` (the tick labels go to `barchart.WithAxisLabels`), so `BarDataFromPoint` still returns the category.
   * `options.show_values` prints each bar's value at its end (`barchart.WithValueLabels`), widening an unpinned range so the labels fit. A value is printed whole or left out, and only a value on the same row can crowd it out. A category with no name and no value is a spacer and prints nothing; a zero bar prints `0`, also under an empty tick label.
   * `series[].symbol` sets the rune a scatter series draws with (default `•`).
   * `options.zero_line` draws a dashed line at Y = 0 when the range crosses zero, on line, scatter and categorical charts, across every plot column whatever the scale of the X axis.
   * `options.nice_ticks` labels linear value axes with round values (1, 2 or 5 × 10^k, or 25 × 10^k) where they fall, and widens the Y range to whole ticks, as Vega-Lite's nice scales do, on line, scatter, timeseries, OHLC, combo and categorical line/scatter charts and their right Y axis (`linechart.WithNiceTicks`, `linechart.NiceRange`, `linechart.NiceRangeWithFormat`, `SetNiceYRange` / `SetNiceY2Range`, and `WithNiceTicks` / `SetNiceTicks` on `timeserieslinechart`, `wavelinechart` and `streamlinechart`). Un-widened Y bounds are retained so `Resize` refits the nice Y range. The labels are never crowded or repeated. A range too large or too small to have round strides (a span beyond `float64`, or values whose neighbours are not distinct) is labelled at its ends and is not widened.
   * `options.legend_position` (`top`, `bottom`, `none`) tells a host that frames the chart where to put its legend. `Build` draws no legend and only validates the value.
 * feat(canvas): `SetTextWithStyle` draws text one cell per terminal column (see `canvas.Continuation` below), skipping ANSI escape sequences. Bar labels and values and the category and tick labels of categorical charts use it, so a double-width or ANSI-styled label no longer shifts the labels after it.
 * fix(timeseries, spec): Block candles: a body edge with a wick beyond it is a full cell or wick, never a half block, so wicks always meet their bodies; the automatic body width leaves the inset first and last candles a column clear of their neighbours. **This changes the output of existing block-candle and auto-width OHLC charts.**
 * fix(barchart): Stacked bars: a segment ending inside a cell that the stack continues past now fills the rest of that cell with the next segment's colour, while segments sharing the outermost fractional cell keep its true total extent on the terminal background. The background was previously set on a discarded copy of the style (lipgloss styles are values), so a sliver of terminal background showed between segments wherever a boundary fell mid-cell. **This changes the output of existing stacked bar charts.**
 * fix(barchart): Horizontal bars size the label column by display width, not bytes, so a name with `…` or accented letters no longer steals plot cells (and the value label of the longest bar).
 * fix(barchart): A vertical bar's label may run on under the following bars while their labels are empty, stopping a column short of the next label, so a caller can label every few bars of an ordered axis (`"0"`, `""`, `""`, `"20"`, …) and keep each label whole. When every bar is labelled, labels are bound by their bar as before, the last one included. Labels are cut and horizontal label columns are sized by display width instead of bytes (growing as bars are pushed), so a multibyte label (`1951–1980`) is no longer cut mid-rune and bars pushed onto a horizontal chart keep their labels. A label takes one canvas cell per terminal column, so a double-width character (`界`) or a combining mark no longer shifts the labels after it away from their bars: a double-width rune is followed by a `canvas.Continuation` cell, which `canvas.View` draws nothing for, overwriting either half clears the other, combining marks are left out, and multi-rune emoji sequences whose first rune is narrower than the cluster are blanked across their full width.
 * fix(picture): Retain submitted browser Kitty shared-memory (`t=s`) frames in `ghosttyKittySharedMemory` until the terminal consumes them (capped at 64 MiB with a 5 s abandoned-frame timeout) and wrap Kitty `tea.Raw` uploads in DEC mode 2026 synchronized output, fixing frame-drop flicker in fast WebGPU browsers (Safari and Chrome).
 * feat(spec): Add opt-in `spec.BuildInteractive` for bar, scatter and heatmap marks: keyboard inspection, click selection, highlight/clear operations, source-field events and selection-preserving resize, with monochrome-friendly ASCII focus/selection badges on solid bars. Existing `spec.Build` behavior is unchanged.
 * feat(examples): Add `spec-styling`, an interactive five-tab gallery for the declarative styling options (also in the WASM gallery as "Spec Styling"), and make `linechart/dualaxis` and `linechart/logscale` resize to fill the terminal window.
 * test(fuzz): Add Go fuzz targets across `barchart`, `canvas`, `buffer`, `graph`, `runes`, `heatmap`, `linechart`, `timeserieslinechart`, `picture`, `chartpicture`, `heatpicture`, `sparkline`, `spec`, and `spec/echarts`, hardening degenerate dimension and range edge cases.
 * chore(deps): Update dependencies across all six modules, including Bubble Tea v2.3.0, Bubbles v2.2.2, Lip Gloss v2.1.1, Ultraviolet, `nimbleterminal.dev/booba` v0.14.0 (migrating from `github.com/NimbleMarkets/go-booba` for examples and `booba-assets`), and wgpu v0.35.7. Retire `wasm.work` and its Bubble Tea fork replacement now that WASM support is upstream, and bump the gallery workflow to TinyGo 0.45.0.

## v2.9.0 (2026-10-28)

 * feat(spec): Add categorical bar/line combo charts in terminal and ECharts output, with left-axis bars and a right-axis line, independent ranges and formats, negative bars, sparse values, and aligned category centers. Terminal `Build` returns `*spec.ComboModel`. Add `examples/combo-categorical` for terminal and HTML rendering. **Behaviour change (terminal):** unsupported mixed-series specs, including timeseries bar/line mixtures, now return an error instead of silently drawing bars as lines.
 * feat(spec): Render categorical line and scatter charts with ordered category labels, sparse line gaps, repeated scatter observations, dual Y axes, log Y scales, and resize redraws. With `x_axis.type: "category"`, terminal `Build` returns `*spec.CategoricalModel`; numeric chart return types are unchanged.
 * feat(spec): Add optional OHLC volume sub-panels through `OHLCPoint.V` (`v`) and `Options.Volume` (`volume`). Terminal `Build` returns `*spec.OHLCModel` when volume is enabled and present, with aligned candle/bar widths, matching up/down colours, an SI volume scale, bottom-only time labels, and resize redraws. Existing panel-off JSON and rendering are preserved.
 * feat(echarts): Implement OHLC candlestick export with an optional second volume grid, linked category axes and data zoom, per-candle volume colours, and an axis tooltip. `ShowGrid` is respected on both grids. Add `examples/ohlc-volume` for terminal and HTML rendering.
 * perf(picture): Render Glyph frames directly at half-block resolution and reuse image, scaler, and ANSI buffers, reducing per-frame work and allocations. Previously returned views remain immutable. **Visual change:** single-pass resampling can produce different filtered colours from the previous two-stage pipeline. Remove the pixterm and disintegration/imaging module dependencies.
 * fix(chartpicture): Report ECharts JSON conversion errors, including unsupported multiple stack groups, instead of proceeding with invalid chart options.
 * chore(deps): Update dependencies across all six modules, including Bubble Tea v2.1.1, go-booba v0.10.7 (examples and asset tool), go-analyze/charts v0.6.4, go-echarts v2.7.3, and wgpu v0.34.5. Adapt shader examples to the updated GPU types API.

## v2.8.0 (2026-10-10)

 * fix(linechart): Reserve enough width for the top Y-axis tick label when it falls between the regular tick steps, preventing labels from overlapping the plot.
 * chore(ci): Add `task ci` as the shared local and GitHub check. It checks Go formatting and module consistency, runs vet and race-enabled tests across all six modules, builds commands and examples, and verifies release packaging and release-script regressions. `task check-tidy` reports untidy module files without changing them.
 * feat(picture): Add `KittyFormatZlib`, which sends raw pixels compressed with zlib (`o=z`): RGB for an opaque frame, RGBA otherwise. It encodes about three times faster than PNG for a comparable payload, since PNG tries every filter on every row. PNG remains the default.
 * feat(linechart): Dual Y axes (#6). A line chart can show a second, right-hand Y axis with its own range, scale (linear or log), label formatter, and label style, so two series on very different scales can share one X axis. Describe an axis with the new `linechart.Axis` value and add it with `SetY2Axis` / `WithY2Axis`; `YAxis` / `SetYAxis` read and set the left axis the same way, and `Y2Axis` / `ClearY2Axis` read and remove the right one. The right axis follows the left one when zooming or moving. `timeserieslinechart`, `wavelinechart`, and `streamlinechart` put a data set on the right axis with `SetDataSetYAxis` / `WithDataSetYAxis`; with a plain `linechart`, map right-axis values with `Y2ToY` and auto-range them with `AutoAdjustY2Range`. `GraphRight` returns the column where the graphing area ends. Charts without a right axis render as before.
 * feat(examples): Add `linechart/dualaxis`, a load (0–1, left axis) and a temperature (5–20 C, right axis) on one time axis. It is in the WASM gallery as "Dual Y Axes".
 * feat(spec): Dual Y axes in the chart spec (#6). `Spec.Y2Axis` (`y2_axis`) describes an optional right-hand Y axis with the same pin, log-scale and format rules as `y_axis`, and `Series.YAxis` (`y_axis: "right"`) puts a series on it. `Build` honours it for line, scatter and timeseries charts and rejects it elsewhere; `echarts.ToECharts` renders it as a right-positioned ECharts axis and puts right-hand series — lines or bars — on it. **Behaviour change (web):** a `type: "bar"` series in a timeseries spec no longer gets its own axis just for being a bar; it shares the left axis unless it says `y_axis: "right"`, which is what the terminal always did. `YAxis.Title` now names the ECharts axes.
 * feat(chartpicture): Add `LineChartOptionFromNTAxes`, which assigns each series to the chart's left or right Y axis and emits a second go-chart Y axis when the `linechart.Model` has one.
 * fix(picture): A source already at its fitted size is copied, not resampled, in all fit modes. An opaque source at exactly target size is returned as is, whatever the background. This removes the largest per-frame cost of a same-size picture.

## v2.7.2 (2026-10-07)

 * feat(sparkline): Add `DrawQuadrants` and `DrawQuadrantsColumnsOnly`, which draw two values per column with quadrant block elements (`▖ ▗ ▄ ▌ ▐ ▙ ▟ █`), doubling horizontal resolution at half-row vertical resolution. Sparklines now keep the latest twice-width values; `Draw`, `DrawColumnsOnly`, and `DrawBraille` still show the latest width values and are unchanged. Add `runes.QuadrantBlock` and the quadrant block constants. The `sparkline` example shows the new mode (#8).
 * fix(linechart): `DefaultLabelFormatter` no longer labels values that round to zero (such as `-0.3`) as `-0`, so an axis can't show both `-0` and `0` (#7).

## v2.7.1 (2026-10-06)

 * fix(license): `LICENSE.txt` is now `LICENSE` with only the MIT text, so pkg.go.dev shows our documentation again. The image exceptions moved to `NOTICE.md`.

## v2.7.0 (2026-10-05)

 * feat(timeserieslinechart): Add `FitYToView` and `FitYToViewWithOpts` to fit the Y viewport to points in the current time window, with dataset selection and an optional zero baseline. Add `TrimBefore` to remove old samples from all datasets and release their storage without changing ranges. Existing auto-ranging remains unchanged. The `linechart/throughput` example demonstrates bounded retention and a Y range that shrinks after a spike expires (#9).
 * fix(buffer): `Float64PointScaleBuffer.Offset` now returns its offset instead of its scale, avoiding redundant rescaling of time-series data.
 * feat(picture): `Toggle` into Kitty mode still no-ops until support is confirmed, but the reason is now available. `picture.KittyUnavailable()` and `ToggleBlocked()` on `picture`, `chartpicture`, `heatpicture`, and `pictureurl` models return `ErrKittyProbePending`, `ErrKittyNotDetected`, or `ErrKittyProbeTimeout` (nil when Kitty is usable). `ForceKittyCapability` is now documented as supported API for terminals the probe can't recognize. The `chartpicture` example shows the reason in a status line when `g` is blocked.

## v2.6.0 (2026-10-01)

 * fix(spec): Numeric-X line charts now join each series' points with braille lines instead of drawing baseline spikes. Linear/log scales, series colours, and Y pins are preserved; singleton points draw as dots. **Behavior/API change from v2.5.0:** `Build` for `ChartTypeLine` returns `*linechart.Model` instead of `*wavelinechart.Model`. Points are connected in input order, with no connection between series.
 * feat(linechart): Add logarithmic axes. `linechart.Scale` is `ScaleLinear` (the default) or `ScaleLog` (base 10), set with `WithXScale` / `WithYScale` or `SetXScale` / `SetYScale` and read with `XScale` / `YScale`; `wavelinechart` exposes both options, `timeserieslinechart` and `streamlinechart` expose `WithYScale`. Ranges, data points, and label formatter values stay in data units. A log axis labels powers of ten on the rows and columns where they fall (adding 2× and 5× when a range holds fewer than three, and falling back to even spacing in a range too narrow for two round values), with the axis steps as the minimum label spacing. Points at or below zero are not drawn and are ignored by auto-ranging, non-positive range bounds are replaced (minimum = maximum/10, or 1..10), and zoom and pan steps are measured in decades. On a log Y axis a `wavelinechart` rests on the bottom of the view range. Linear axes are unchanged.
 * feat(heatmap): Heatmaps can draw filled cells and name their rows and columns. `WithCellSize` draws each point as a block that tiles the plot instead of a single character, and `WithXLabels` / `WithYLabels` (or `SetXLabels` / `SetYLabels`) draw column names under the plot and row names, centred on their rows, in a margin to its left. Existing heatmaps are unchanged unless they opt in.
 * feat(examples): Add `heatmap/labels`, a day-by-time heatmap with filled cells and row and column names, with keys to toggle the labels and resize the chart. It is in the WASM gallery as "Heatmap (labels)".
 * feat(spec): Heatmaps are now drawn as filled blocks with their `x_axis.labels` and `y_axis.labels`; previously each cell was one isolated character and the labels were ignored. **Behavior change:** row 0 (and `y_axis.labels[0]`) is now the top row, as in flint heatmaps, where it used to be the bottom; heatmaps with no labels fill the whole chart; a negative cell index is a `Build` error.
 * feat(spec): Add a logarithmic axis scale. `XAxis.Scale` / `YAxis.Scale` accept `"linear"` (`spec.ScaleLinear`, the default when empty) or `"log"` (`spec.ScaleLog`, base 10); `Validate` rejects other values. `Build` honours a log Y axis for line, scatter, timeseries, and OHLC charts and a log X axis for line and scatter, using the chart models' own log scale. Unpinned bounds widen to whole decades, `YAxis.Min` / `Max` stay in data units with the same one-sided pin rule, and `Format` applies as on a linear axis (with a short k/M default when unset). It is a `Build` error to ask for a log axis on bar, heatmap, or sparkline charts or on a time X axis, or to put a value or pin `<= 0` on one. `echarts.ToECharts` ignores `scale` for now. See "Logarithmic axes" in `spec/README.md`.
 * feat(examples): Add `linechart/logscale`, a time series on a log Y axis with a key to toggle linear/log and zoom the Y axis. It is in the WASM gallery as "Log Scale".

## v2.5.0 (2026-09-30)

 * fix(wasm-build): build TinyGo demos with `-gc=boehm`, fixing the slow "GPU Shaders (TinyGo)" gallery demo.
 * feat(spec): Add `spec` package for surface-agnostic chart specifications: a JSON-marshalable `spec.Spec` (type, axes, format directives, series, heat data, OHLC points, options, theme) that `spec.Build` renders to a bar, line, timeseries, scatter, heatmap, sparkline, or candlestick (OHLC) model. `Validate` catches structural mistakes up front. See `spec/README.md` for the schema and the per-surface fidelity matrix.
   * The web surface lives in its own nested module, `github.com/NimbleMarkets/ntcharts/spec/echarts/v2` (`echarts.ToECharts(s)`), published with the `spec/echarts/v2.X.Y` tag, so the go-echarts dependency stays out of the core library. `spec.PointX`, `spec.PointTime`, and `spec.DeriveBarLabels` are exported for surfaces to share.
   * Bar charts forward `y_axis.min` to `barchart.WithMinValue` (negative bars extend the floor automatically); `Validate` also rejects an unknown `x_axis.type` or `series.type`.
   * Terminal builders preserve one-sided Y pins, widen singleton time ranges, and reject insufficient plot space and equal explicit Y bounds. Shared `Data.XAxisData` supplies omitted X values for bar, line, scatter, and timeseries charts; `DeriveBarLabels` accepts `spec.Data`. Heatmap colour-domain pins work independently, and dense matrices map `Matrix[y][x]` to the same cells as sparse data. OHLC requires exactly one series. ECharts bar charts honour the theme palette.
 * feat(timeserieslinechart): `DrawCandleWithOpts` draws OHLC candles with multi-column bodies, edge insets (so candles at the axis or chart edge shift inward instead of losing part of their body), and a choice of line-rune or solid block bodies through `DrawCandleOpts.Block`. New `graph.DrawCandlestickBottomToTopWide` and `graph.DrawCandlestickBlockBottomToTop` primitives and the `runes.UpperHalfBlock` constant back them. Candles outside the time viewport remain clipped. **Behavior change:** `DrawCandle` now includes candles exactly at the viewport's maximum timestamp.
 * fix(linechart): the final X tick uses the true axis maximum. When its label does not fit left-anchored, it is right-aligned if the entire span and its left neighbour are free. Labels that cannot fit, collide, or repeat the preceding label remain hidden. **Behavior change:** final labels may change value or visibility; existing demo captures may differ.
 * fix(picture): query the terminal for Kitty shared-memory (`t=s`) support at startup, and send direct frames unless it answers `OK`. Frames were silently dropped on remote hosts and in terminals that cannot read the objects.
 * feat(shaders): time each stage of a frame. The header gains a line dividing R into `setup / submit / map / copy`, and `-report` adds per-stage summaries (mean, median, 95th percentile over the last 600 frames), startup times, heap size, and the compiler. Existing report fields are unchanged. The browser build publishes the same report in `globalThis.ntchartsShadersReport`.
 * feat(shaders): add `-medium shm|direct`, and read flags from the page's query string in the browser (`?preset=julia&medium=direct`).

## v2.4.0 (2026-09-28)

 * **Import migration:** the optional chartpicture module is now `github.com/NimbleMarkets/ntcharts/picture/chartpicture/v2`. Update imports from `github.com/NimbleMarkets/ntcharts/v2/picture/chartpicture` and run `go get github.com/NimbleMarkets/ntcharts/picture/chartpicture/v2@v2.4.0`. The old path was a valid package in the root module through v2.2.0; splitting it into a nested module in v2.3.0 broke remote resolution. Core library import paths are unchanged.
 * chore(release): the root, chartpicture, examples, and shaders modules now share the same release version, with directory-prefixed tags for nested modules. Local development uses workspaces; published modules have no local replacements. Tidy preserves released sibling checksums, and releases generate new hashes in dependency order before tagging. `task check-release` verifies standalone builds with readonly module files, vendoring, checksums, dependency isolation, and demo installation using temporary Git tags before anything is published. CI fetches full history and tags so a new unreleased changelog section can still resolve older pinned modules.
 * feat(wasm-build): each demo page includes a native `go run ...@latest` command using its owning module's path.
 * fix(chartpicture): `BarChartOptionFromNT` now forwards the bar chart's minimum to the image value axis and stacks multi-value bars, so the go-analyze image matches the glyph chart, including negative segments below the baseline. **Behavior change:** multi-value bars were previously drawn grouped side by side in the image.
 * feat(examples): the shaders and picture demos request the Kitty shared-memory medium (`picture.KittyMediumSharedMemory`), so in the gallery with booba 0.7.0 frames are handed to the terminal as raw RGBA buffers instead of PNG escape streams; unsupported terminals fall back to direct PNG automatically. The shaders stats line now names the transport actually used (`shm`, `png`, or `rgba`).
 * fix(shaders): the browser build passes `tea.WithoutSignalHandler()`, since TinyGo 0.42.0's `os/signal` loop spins without yielding and hung the TinyGo gallery demo. Signals are meaningless in a browser, so the Go build is unaffected.
 * chore(deps): update to [go-booba v0.7.0](https://github.com/NimbleMarkets/go-booba) (GPU terminal renderers, browser Kitty shared-memory images, faster input echo), bubbletea v2.0.10, and the matching bubbletea WASM fork. **ntcharts now requires Go 1.26.8+.**
 * feat(wasm-build): demos can set `toolchain: tinygo` in `web/demos.yaml` to be compiled with TinyGo (`-opt=2 -no-debug`) and served with TinyGo's `wasm_exec.js`. The gallery gains "GPU Shaders (TinyGo)", the same source at about a third of the wasm size. Building the site now needs TinyGo 0.42.0+, or `-skip-tinygo`.
 * feat(shaders): the shaders example joins the live WASM gallery, running its WGSL compute shaders on the browser's WebGPU. Browsers without WebGPU see an explanatory message instead of a blank terminal.
 * chore(shaders): starting with v2.4.0, run the shader gallery without a clone using `go run github.com/NimbleMarkets/ntcharts/examples/shaders/v2@latest`. It is published with the `examples/shaders/v2.X.Y` tag and remains isolated from ordinary examples and core library dependencies.
 * feat(picture): add opt-in raw RGBA and shared-memory Kitty transport, with PNG/direct fallback when shared-memory creation is unavailable. Native shared memory requires a local compatible terminal; direct transmission supports SSH.
 * feat(picture): expose requested/actual transport metadata and signed Kitty placement depth. Preserve per-chunk tmux framing for PNG and RGBA, and single wrapping for shared-memory references.

## v2.3.0 (2026-09-26)

 * **Bidirectional bar charts:** positive and negative values stack around a floating zero axis, with improved fractional rendering and hit testing (#13).
 * **Kitty graphics improvements:** automatic tmux passthrough, faster frame encoding, and a fix for animation flicker at reduced resolution.
 * **New demos and diagnostics:** a WebGPU shader example, `kitty-probe`, and a `kitty-animation` diagnostic.
 * **Leaner dependencies:** separate modules and opt-in image decoder registration via `picture/decoders`. **Breaking change:** `picture` no longer registers image decoders automatically.
 * **Go 1.26+ required**, alongside updated dependencies and a unified `task release` workflow.

<details>
<summary>Full release notes</summary>

 * fix(picture): fix animation flicker when `KittyResolutionFactor` is below 1. Geometry bookkeeping now uses the same scaled cell-pixel dimensions as encoding, so unchanged animation frames no longer emit a Kitty image delete.
 * chore(deps): update Go dependencies (bubbles v2.2.1, bubbletea v2.0.9, lipgloss v2.0.6, go-analyze/charts v0.6.1, and others) and GitHub Actions. **ntcharts now requires Go 1.26+.**
 * chore(build): scope the bubbletea WASM fork to a dedicated `wasm.work` workspace used only by the WASM showcase build. Normal builds and tests now use upstream `charm.land/bubbletea/v2`, matching what library consumers resolve.
 * feat(barchart): support negative values (#13). Within a bar, positive segments stack up (or right) from zero and negative segments stack down (or left), and the axis moves to wherever zero falls. Added `SetMin`, `MinValue`, and `WithMinValue`; `AutoMaxValue` now tracks the minimum as well. **Behavior change:** negative values were previously drawn as zero. New `graph.DrawColumnTopToBottom` and `graph.DrawRowRightToLeft` draw the downward and leftward bars, using inverse block elements in reverse video for fractional ends.
 * fix(barchart): handle bidirectional rendering (#13) and hit-test edge cases. Fractional negative stacks preserve their total visible length and existing boundary colors; when two segments share a fractional cell with the background, the segment occupying more of that cell supplies its color. Charts with only one drawable cell show the larger side instead of disappearing (positive wins ties). Hit testing respects rounded bar endpoints and clipping, excludes labels and out-of-canvas points, and safely handles cleared charts. Added regression coverage for horizontal and vertical charts, tiny layouts, and shared stack boundaries.
 * feat(picture): add automatic tmux passthrough wrapping for Kitty graphics, with `picture.SetTmuxPassthrough` for programmatic control. Each 4 KiB Kitty chunk is wrapped in its own DCS so large images are not discarded by tmux's input buffer limit. Added `NTCHARTS_TMUX_PASSTHROUGH` and `NTCHARTS_KITTY` environment variables for easy runtime overrides. When passthrough is enabled, tmux counts as a positive signal for the Kitty capability probe, since the outer terminal's environment is hidden.
 * perf(picture): encode Kitty images with `png.BestSpeed`. Frames encode faster at the cost of somewhat larger payloads.
 * feat(kitty): add `kitty-probe` test program, with transport diagnostics and JSON reports
 * feat(examples): add `kitty-animation` picture transport lifecycle diagnostic
 * feat(examples): add `shaders` example, running WebGPU WGSL shaders via `wgpu` and compositing them with a `picture.Model`. It has its own Go module; run it with `task shaders`. The `m` key (or `-mosaic`) shows four shaders at once in a 2×2 mosaic composed into a single picture frame. The `s` key (or `-source`) shows the shader's WGSL source with syntax highlighting beside the image.
 * feat(ci): Restructure `go.mod` into subdirectories, to shield users from unnecessary dependencies.
 * chore(release): add `task release VERSION=v2.X.Y`, which bumps the nested modules, dates the changelog, commits, and tags the root and `picture/chartpicture/v0.X.Y` together.
 * feat(picture): Add `picture/decoders` package for automatic registration of `Image` decoders like PNG.  Previously, `picture` would pull these in automatically, even if one didn't need it. **BREAKING**

</details>

## v2.2.0 (2026-05-28)

  * feat(picture): detect Kitty graphics support and gate Toggle on capability.  In other words, don't blast the terminal with characters when it doesn't support Kitty graphics. `QueryKittySupport` gates the probe based on environment variables; `ForceKittyCapability` can override detection.
  * feat(picture): add `GridImage` for composing logical-cell boards and sprites into a single image for grid-aligned Kitty UIs. The config uses explicit logical-grid and terminal-cells-per-cell fields, defaults to nearest-neighbor scaling for crisp board/tile sprites, and includes a full-board `DrawOverlay` helper for grid lines and effects.
  * feat(picture): add `FitAnchor` (`AnchorCenter`, `AnchorTop`, `AnchorBottom`, `AnchorLeft`, `AnchorRight`) for `FitCover` cropping. `Config.Anchor` and `Model.Anchor()` /
  `Model.SetAnchor()` let callers preserve a specific edge when cover-scaling overflows; the zero value remains `AnchorCenter`, matching previous center-crop behavior. `chartpicture`,
  `heatpicture`, and `pictureurl` forward the same anchor config/accessors for API parity.
  * feat(picture): add `KittyResolutionFactor` to scale encoded Kitty image resolution, saving rendering bandwidth and CPU.
  * feat(yomamma): add Mother's Day example app.
  * feat(wasm): add cooperative yielding (`yieldToJS`) during heavy rendering, and enhance web demo UI and builder.
  * fix(examples): enable AltScreen in full-screen views to restore terminal state on exit.
  * fix(kitty): improve rendering robustness under Kitty graphics (geometry-based staleness, deferred commits, capability timeouts).
  * Various bug fixes and performance improvements.

## v2.1.0 (2026-05-01)

  * **BREAKING (visual only):** `picture.Model` in Kitty mode now defaults to `FitContain` (preserve aspect ratio, letterbox) instead of stretching to fill the cell rectangle. Glyph and Kitty paths now produce identical aspect ratio. Restore previous Kitty behavior with `picture.Config{Fit: picture.FitFill}`.
  * feat(picture): add `FitMode` (`FitContain`, `FitFill`, `FitCover`), `Config.Fit`, `Model.Fit()`, `Model.SetFit()`. Both render paths flow through a shared `prepareSource` helper so fit semantics are applied identically in Glyph and Kitty modes. `chartpicture`, `heatpicture`, and `pictureurl` add the same `Config.Fit` field and `Fit()` / `SetFit()` forwarders for API parity.
  * fix(picture): Glyph mode uses ansimage's `ScaleModeResize` (rather than `ScaleModeFit`) so terminals reporting non-1:2 cell pixel ratios (line-spacing, retina cells) no longer cause Glyph to letterbox while Kitty fills. `prepareSource` already applies the chosen `FitMode`, so the half-block grid just renders the prepared bitmap at exactly `(cols, rows*2)`.
  * feat(examples/picture): `f` key cycles fit modes (Contain → Fill → Cover) on both panes; footer shows the current fit.
  * Replace `github.com/eliukblau/pixterm => github.com/NimbleMarkets/pixterm` until bugfixes are upstreamed
  * fix(kitty): geometry-change renders now delete the previous placement before re-transmitting, fixing stuck-at-old-geometry behavior in Ghostty (and other terminals where TransmitAndPut at new c/r doesn't relocate an already-on-screen virtual placement)
  * Add [web-based demos](https://nimblemarkets.github.io/ntcharts) using [`go-booba`](https://github.com/NimbleMarkets/go-booba)
  * feat(picture): add `Config.CellPixelWidth` / `CellPixelHeight`,
      `Model.SetCellPixelSize` / `CellPixelSize`, and `Model.Init` /                                                                         
      `RequestCellSize` 
  * fix(canvas,picture): clamp negative dims to 0 in `canvas.Model.Resize`,                                                                
      `picture.Model.SetSize`, and `chartpicture.Model.SetSize`
  * feat: add [`picture/heatpicture`](https://github.com/NimbleMarkets/ntcharts/blob/v2.11.0/examples/README.md#heat-picture) — continuous-field heatmap rendered through `picture.Model`. Sampler-driven (`func(x, y float64) float64`); Kitty mode samples at full terminal-pixel resolution for smooth gradients, Glyph mode samples at half-block resolution for fast fallback. Includes a render throttle (one in-flight at a time, with dirty-flush follow-up) and a runtime `SamplingFactor` knob to trade quality for animation smoothness on large terminals. New `examples/heatpicture/perlin` demo.

## v2.0.3 (2026-04-28)
 
[`chartpicture`](https://github.com/NimbleMarkets/ntcharts/blob/v2.11.0/examples/README.md#chart-picture) is experimental. It renders charts as images; it can also bridge Apache ECharts.  It is not very useful unless your terminal supports the Kitty Graphics Protocol.  We are exploring how to improve it, but wanted to share with the community.

 * feat: add `picture/chartpicture` package — renders [github.com/go-analyze/charts](https://github.com/go-analyze/charts) chart images via the embedded `picture.Model`
   * `chartpicture.Model` produces chart frames asynchronously through `tea.Cmd`
   * Recipes for common sources: `WithLineRecipe`, `WithBarRecipe`, `WithEChartsJSONRecipe`, `WithPainterFuncRecipe`
   * Configurable via `WithChartSource`, `WithRecipe`, `WithKittyID`, `WithBackground`, `WithTheme`
   * Bridges `barchart.Model` and `linechart.Model` directly via the new `barchart.Model.Data()` accessor
 * fix: propagate streamlinechart height fix to wave/timeserieslinechart (#7)
 * Correctness and security fixes

## v2.0.2 (2026-04-27)

 * feat: add [`picture` and `pictureurl`](https://github.com/NimbleMarkets/ntcharts/blob/v2.11.0/examples/README.md#picture)
 * feat: add controls to prevent intentional or accidental memory bombs (#12 #17)
   * add `DefaultMaxPoints` global and `config.MaxInterpolationPoints`
   * add `GetLinePointsWithLimit` and `GetCirclePointsWithLimit`
 * chore: update Golang dependencies

## v2.0.1 (2026-04-13)

 * feat: Support millisecond resolution in timeseries line chart (#15)
 * fix: linechart label glitch (#16)
 * ci: Update GitHub Action versions and add test phase

## v2.0.0 (2026-02-28)

 * Upgrade to BubbleTea v2.0.0 -- official release! :tada:

## v2.0.0-beta.6 (2026-01-10)

 * Fix incorrect height in streamlinechart (#7)

This was teased out by adding better test scaffolding
and then asking an LLM for help.

## v2.0.0-beta.5 (2026-01-08)

 * Upgrade to BubbleTea v2.  This lives in the `v2` branches.
 * Thanks to **@kpumuk** for this contribution.

NOTE: The `v2` designation is for BubbleTea API compatibility.  The `ntcharts` API is still subject to change, as indicated by `beta`.

## v0.4.0 (2026-01-08)

 * Bug fixes and added [GitHub Actions](https://github.com/NimbleMarkets/ntcharts/actions) to test builds

## v0.3.1 (2024-12-17)

 * Sanitize AoC example

## v0.3.0 (2024-12-14)

Initial Heatmap support is here! :tada:   It is still missing axis labels and better UX.  We are still exploring the API.  Please provide feedback on GitHub.

 * ADD: Initial [heatmap support](https://github.com/NimbleMarkets/ntcharts/blob/v2.11.0/examples/README.md#heatmap) (#2)
 * FIX: `canvas.SetRune` did not honor Canvas' default style.
 * ADD: `canvas.SetRuneWithStyle` and `canvas.GetCellStyle`

## v0.2.0 (2024-11-15)

 * Add [candlestick/OHLC support](https://github.com/NimbleMarkets/ntcharts/blob/v2.11.0/examples/README.md#candlesticks) with (#3)
 * Added `ntcharts-ohlc` example
 * Thanks to @tonyling for this work.

## v0.1.2 (2024-03-28)

 * Fix pkgsite documentation and badges.

## v0.1.0 (2024-03-28)

 * Welcome to the world `ntcharts`! :tada:
