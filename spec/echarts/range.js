function(horizontal, labels) {
    return function(params, api) {
        const slot = api.value(0);
        const lane = api.value(8), count = api.value(9);
        const band = api.size([1, 1])[horizontal ? 1 : 0];
        const pitch = band * 0.76 / count;
        const half = Math.max(0.5, pitch * 0.44);
        const color = api.visual('color');
        const shapes = [];
        const grid = params.coordSys;
        const marks = [{type:'group', children:shapes, clipPath:{type:'rect',
                       shape:{x:grid.x,y:grid.y,width:grid.width,height:grid.height}}}];
        const minPixel = horizontal ? grid.x : grid.y;
        const maxPixel = minPixel + (horizontal ? grid.width : grid.height);
        function visible(v) {
            return v >= minPixel - 0.001 && v <= maxPixel + 0.001;
        }

        function coord(v) {
            return api.coord(horizontal ? [v, slot] : [slot, v]);
        }
        const center = coord(api.value(1))[horizontal ? 1 : 0] + (lane - (count - 1) / 2) * pitch;
        function pixel(v) {
            return coord(v)[horizontal ? 0 : 1];
        }
        function point(v, offset) {
            return horizontal ? [v, center + offset] : [center + offset, v];
        }
        function line(from, to, stroke, width) {
            shapes.push({type:'line', shape:{x1:from[0], y1:from[1], x2:to[0], y2:to[1]},
                         style:{stroke:stroke, lineWidth:width}});
        }
        function rule(v, radius, stroke, width) {
            line(point(v, -radius), point(v, radius), stroke, width);
        }
        function whisker(v, base) {
            if (!Number.isFinite(v)) return;
            const tip = pixel(v);
            line(point(tip, 0), point(pixel(base), 0), color, 1.5);
            rule(tip, half * 0.65, color, 1.5);
        }
        function glyph(v, code) {
            if (!code || !visible(v)) return;
            const p = point(v, 0);
            marks.push({type:'text', style:{x:p[0], y:p[1], text:String.fromCodePoint(code),
                         align:'center', verticalAlign:'middle', fontSize:16, fill:color}});
        }

        const start = api.value(1), end = api.value(2);
        const a = pixel(start), b = pixel(end);
        whisker(api.value(3), Math.min(start, end));
        whisker(api.value(5), Math.max(start, end));
        if (api.value(6) || api.value(7)) {
            line(point(a, 0), point(b, 0), color, 2);
            glyph(a, api.value(6));
            glyph(b, api.value(7));
        } else {
            const origin = point(Math.min(a, b), -half);
            const span = Math.max(1, Math.abs(b - a));
            shapes.push({type:'rect', shape:{x:origin[0], y:origin[1],
                         width:horizontal ? span : half * 2, height:horizontal ? half * 2 : span},
                         style:{fill:color}});
        }
        const mid = api.value(4);
        if (Number.isFinite(mid)) {
            rule(pixel(mid), half, 'white', 4);
            rule(pixel(mid), half, '#17202a', 2);
        }
        if (labels && visible(b)) {
            const direction = b >= a ? 1 : -1;
            const p = point(b + direction * (api.value(7) ? 16 : 6), 0);
            marks.push({type:'text',style:{x:p[0],y:p[1],
                        text:labels[params.dataIndex],fill:color,
                        align:horizontal ? (direction > 0 ? 'left' : 'right') : 'center',
                        verticalAlign:horizontal ? 'middle' : (direction > 0 ? 'top' : 'bottom')}});
        }
        return {type:'group', children:marks};
    };
}
