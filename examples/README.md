# Examples

Starting with the v2.4.0 release, run examples without cloning the repository:

```sh
go run github.com/NimbleMarkets/ntcharts/examples/v2/quickstart@latest
go run github.com/NimbleMarkets/ntcharts/examples/v2/barchart/vertical@latest
```

Use `@v2.4.0` instead of `@latest` to select that release. GPU shaders have their
own module: `go run github.com/NimbleMarkets/ntcharts/examples/shaders/v2@latest`.

When you run `task`, all of the examples are built into the the `bin` directory of `ntcharts`.  So run any example below like so: `./bin/ntcharts-quickstart`.

These [examples are live](https://nimblemarkets.github.io/) at https://nimblemarkets.github.io/ntcharts/.  They were compiled to WASM and embedded in HTML using [`NimbleTerminal/booba`](https://github.com/NimbleTerminal/booba).

## GPU shader gallery

The [shader gallery](shaders/README.md) runs six animated WGSL presets inside the
terminal, with fullscreen, parameter controls and live rendering/encoding
timings. It has an isolated `go.mod`, is included in the default example build,
and runs in the live gallery on browsers with WebGPU, both as a Go build and
as a [TinyGo](https://tinygo.org) build of the same source:

```sh
task shaders
# Or: task shaders -- -fullscreen -slideshow=8s
```

## Quickstart

This [tutorial](quickstart/README.md) creates a simple [Time Series Chart](#time-series) with two data sets utilizing the Bubble Tea framework, Lip Gloss for styling and BubbleZone for mouse support.

`ntcharts-quickstart` [(source)](./quickstart/main.go) <br>
<img src="quickstart/demo.gif" alt="quickstart gif" width="400"/>

## Canvas

A Canvas provides a 2D grid to plot arbitrary runes supporting [Lip Gloss](https://github.com/charmbracelet/lipgloss) styles and uses [BubbleZone](https://github.com/lrstanley/bubblezone) for mouse support.

`ntcharts-canvas-logo` [(source)](./canvas/logo/main.go)<br>
<img src="canvas/logo/demo.gif" alt="logo canvas gif"/>

## Graphing

There are various graphing functions for drawing runes onto the Canvas.

### Braille

`ntcharts-graph-braille` [(source)](./graph/braille/main.go)<br>
<img src="graph/braille/demo.gif" alt="braille graph gif"/>

### Candlesticks

`ntcharts-graph-candlesticks` [(source)](./graph/candlesticks/main.go)<br>
<img src="graph/candlesticks/demo.gif" alt="candlesticks graph gif"/>

### Circles

`ntcharts-graph-circles` [(source)](./graph/circles/main.go)<br>
<img src="graph/circles/demo.gif" alt="circles graph gif"/>

### Columns

`ntcharts-graph-columns` [(source)](./graph/columns/main.go)<br>
<img src="graph/columns/demo.gif" alt="columns graph gif"/>

### Lines

`ntcharts-graph-lines` [(source)](./graph/lines/main.go)<br>
<img src="graph/lines/demo.gif" alt="lines graph gif"/>

### Rows

`ntcharts-graph-rows` [(source)](./graph/rows/main.go)<br>
<img src="graph/rows/demo.gif" alt="rows graph gif"/>

### Text along a path

The [compass example](../canvas/graph/examples/text/main.go) repeats a dot around a circle, spaces four labels evenly around it and draws the needle along a line. Run `go run ./canvas/graph/examples/text` from the repository root.

## Bar Chart

Barcharts displays values as either horizontal rows or vertical columns.
Negative values extend from the axis in the opposite direction of positive values, so one chart can show both.
The axis follows the data range automatically, or is fixed with `WithMaxValue` and `WithMinValue`.

### Rows

`ntcharts-barchart-horizontal` [(source)](./barchart/horizontal/main.go)<br>
<img src="barchart/horizontal/demo.gif" alt="horizontal barchart gif"/>

### Columns

`ntcharts-barchart-vertical` [(source)](./barchart/vertical/main.go)<br>
<img src="barchart/vertical/demo.gif" alt="vertical barchart gif"/>

## Line Chart

Linecharts displays (X,Y) data points onto a 2D grid in various types of charts.

### Circles

Circles can be displayed with a given point and radius.

`ntcharts-linechart-circles` [(source)](./linechart/circles/main.go)<br>
<img src="linechart/circles/demo.gif" alt="circles linechart gif"/>

### Lines

Lines can be displayed between two points.

`ntcharts-linechart-lines` [(source)](./linechart/lines/main.go)<br>
<img src="linechart/lines/demo.gif" alt="lines linechart gif"/>

### Scatter

Scatter charts can be created by plotting abitrary runes onto (X,Y) coordinates.

`ntcharts-linechart-scatter` [(source)](./linechart/scatter/main.go)<br>
<img src="linechart/scatter/demo.gif" alt="scatter linechart gif"/>

### Streaming

Streaming charts display a continuous a line moving across the Canvas from the right side to the left side.

`ntcharts-linechart-streaming` [(source)](./linechart/streaming/main.go)<br>
<img src="linechart/streaming/demo.gif" alt="streaming linechart gif"/>

### Time Series

Time series charts have values on the Y axis and time values on the X axis.

`ntcharts-linechart-timeseries` [(source)](./linechart/timeseries/main.go)<br>
<img src="linechart/timeseries/demo.gif" alt="timeseries linechart gif"/>

### Rolling Throughput

Two transfer-speed series retain the last minute plus one sample for edge
interpolation. `TrimBefore` bounds storage, and `FitYToViewWithOpts` fits the
visible data with a zero baseline. Watch the Y range shrink when the initial
3.5 GB/s spike leaves the window about ten seconds after startup.

Run `go run ./linechart/throughput` from the examples directory.
[(source)](./linechart/throughput/main.go)

### Log Scale

A time series chart can use a logarithmic Y axis (`linechart.ScaleLog`). Labels fall on powers of ten and equal ratios are equal distances, so data that grows by orders of magnitude stays readable. Press `l` to switch the same chart between a linear and a log axis, and `+` / `-` to zoom the Y axis.

`ntcharts-linechart-logscale` [(source)](./linechart/logscale/main.go)<br>
<img src="linechart/logscale/demo.gif" alt="log scale linechart gif"/>

### Dual Y Axes

A line chart can show a second Y axis on the right with its own range, scale, and labels. Here a load between 0 and 1 (green, left axis) and a temperature between 5 and 20 C (red, right axis) share one time axis. Press `+` / `-` to zoom the Y axes; the right axis follows the left one.

`ntcharts-linechart-dualaxis` [(source)](./linechart/dualaxis/main.go)<br>
<img src="linechart/dualaxis/demo.gif" alt="dual Y axes linechart gif"/>

### Wave Line

Wave line charts display a continuous a line going across the line chart.

`ntcharts-linechart-wavelines` [(source)](./linechart/wavelines/main.go)<br>
<img src="linechart/wavelines/demo.gif" alt="wavelines linechart gif"/>

## Sparkline

Sparklines displays data moving across the Canvas from the right side to the left side.

`ntcharts-sparkline` [(source)](./sparkline/main.go)<br>
<img src="sparkline/demo.gif" alt="sparkline gif"/>

## Heatmap

Heatmaps display (x,y) data over a grid with color mapping. 

`ntcharts-heatmap-simple` [Simple Heatmap (source)](./heatmap/simple/main.go)<br>
<img src="usage/heatmap.png" alt="simple heatmap image" width='100'/>

`ntcharts-heatmap-aoc2024` [AoC 2024.4 Heatmap (source)](./heatmap/aoc2024/main.go)<br>
<img src="heatmap/aoc2024/aoc2024_4.jpg" alt="heatmap aoc2024 image" width="300"/>

`ntcharts-heatmap-functor` [Functors TUI(source)](./heatmap/functors/main.go)<br>
<img src="heatmap/functor/functor1.png" alt="heatmap functors still" width="200"/>
<img src="heatmap/functor/functor2.png" alt="heatmap functors still" width="200"/>

`ntcharts-heatmap-perlin` [Perlin Noise TUI (source)](./heatmap/perlin/main.go)<br>
<img src="heatmap/perlin/perlin.png" alt="heatmap perlin still" width="300"/>

`ntcharts-heatmap-labels` [Labelled Heatmap (source)](./heatmap/labels/main.go)<br>
An index grid drawn as filled cells (`heatmap.WithCellSize`) with row and column names (`WithXLabels` / `WithYLabels`). Press `l` to drop the labels and `-` / `+` to resize; labels that no longer fit are dropped rather than overdrawn.<br>
<img src="heatmap/labels/demo.gif" alt="labelled heatmap gif"/>

## Picture

`picture` displays a Golang [`image.Image`](https://pkg.go.dev/image) via Glyph (colored block) or full Kitty terminal graphics.  `pictureurl` adds HTTP loading features. (For details on running Kitty graphics inside tmux, see [KITTY.md](../KITTY.md)).

The example's source image is a hand-made 1-bit recreation of Hokusai's waves:
 [*01 of 36 views of Mt Fuji by hypertalking*](https://www.hypertalking.com/2023/05/08/1-bit-pixel-art-of-hokusais-the-great-wave-off-kanagawa/)

`g` toggles Glyph ↔ Kitty; `f` cycles fit mode (Contain → Fill → Cover); `q` quits.

`ntcharts-picture` [(source)](./picture/main.go)<br>
<img src="picture/demo.gif" alt="picture wave image"/>

`ntcharts-picture-grid` [(source)](./picture/grid/main.go)<br>
Composes sprites into a `picture.GridImage`, then renders that single bitmap with `FitFill` so logical board coordinates stay aligned with Kitty terminal cells.

`ntcharts-picture-simple` is a minimal example [(source)](./picture/simple/main.go)

## Chart Picture

`chartpicture` displays a [github.com/go-analyze/charts](https://github.com/go-analyze/charts) chart via an embedded `picture.Model`.  In the example, you may toggle between a random line chart and bar chart.  You can toggle between `glyph` mode and Kitty Graphics mode.

`ntcharts-chartpicture` [(source)](./chartpicture/main.go)<br>
<img src="chartpicture/demo.gif" alt="chartpicture animated image"/>

## Heat Picture

`heatpicture` is a continuous-field heatmap rendered through an embedded `picture.Model` — a `Sampler func(x, y float64) float64` is sampled at full terminal-pixel resolution in Kitty mode (smooth gradients, no cell-grid quantization), and at half-block resolution in Glyph mode for fast fallback.  Compared to `heatmap` (which stores sparse data points and renders one solid color per cell), `heatpicture` is the right fit for function-driven sources where every pixel can be sampled cheaply.

The Perlin demo animates a 2D Perlin-noise field. `<space>` starts/stops the animation; `t` toggles Glyph ↔ Kitty; `F` cycles the sampling factor (1.0 → 0.5 → 0.25) to trade quality for animation smoothness on large terminals; `g`/`i` cycle/invert the gradient; `a`/`z`, `s`/`x`, `d`/`c`, `f`/`v` adjust α, β, n, and seed.  The info bar shows per-frame render time and frame/composite counters.

`ntcharts-heatpicture-perlin` [(source)](./heatpicture/perlin/main.go)

## Categorical combo

[`combo-categorical`](combo-categorical/main.go) renders profit bars on the left
axis and a margin line on the right, with negative values and a missing point.
From the repository root, run `go run ./examples/combo-categorical`; optionally
add `-html /tmp/combo.html` to render the same spec with ECharts. See the
[combo spec contract](../spec/README.md#categorical-barline-combo).

## Spec styling gallery

`ntcharts-spec-styling` ([`spec-styling`](spec-styling/main.go)) is a full-terminal
interactive TUI showcasing `spec` styling and layout options (`show_values`,
sparse `tick_labels`, scatter `symbol`s, `zero_line`, `nice_ticks` with live
`Resize` refitting, wide CJK category labels, and block vs. line candlesticks).
Use `1`–`5` (or `tab`) to switch charts, resize the terminal window (or step
dimensions with `+`/`-`, `[`/`]`, `j`/`k`, and `f` to re-fit), and toggle
per-chart options shown in the status bar.
