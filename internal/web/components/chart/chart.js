(() => {
  const volume = new Intl.NumberFormat("en-US");
  const compact = new Intl.NumberFormat("en-US", { notation: "compact", maximumFractionDigits: 1 });
  const monthName = new Intl.DateTimeFormat("en-US", { month: "short", timeZone: "UTC" });
  const axisFont = "11px system-ui, sans-serif";
  const dayMillis = 86_400_000;
  const percent = new Intl.NumberFormat("en-US", {
    style: "percent", signDisplay: "exceptZero", minimumFractionDigits: 2, maximumFractionDigits: 2,
  });
  const returnPercent = (indexValue) => percent.format(indexValue / 100 - 1);
  const hasCandle = (point) => Number.isFinite(point.open) && Number.isFinite(point.high) && Number.isFinite(point.low);
  const clamp = (value, min, max) => Math.max(min, Math.min(value, max));

  function connectChart(panel, canvas, data) {
    const forex = canvas.dataset.chart === "forex";
    const intraday = canvas.dataset.chart === "intraday";
    const comparison = canvas.dataset.chart === "comparison";
    const dailyField = { forex: "rate", price: "price", comparison: "primary" }[canvas.dataset.chart];
    const monthRange = panel.querySelector(".price-chart-ranges [aria-current]")?.textContent === "1M";
    const digits = forex ? 4 : 2;
    const price = new Intl.NumberFormat("en-US", {
      minimumFractionDigits: digits,
      maximumFractionDigits: digits,
    });
    const formatAverage = comparison ? returnPercent : (value) => price.format(value);
    const precision = 10 ** -digits;
    const context = canvas.getContext("2d");
    if (!context) return;
    let points;
    try {
      points = JSON.parse(data.textContent);
    } catch {
      return;
    }
    if (!Array.isArray(points) || !points.length) return;

    // Draw the primary candles on the shared base-100 axis. Hover shows raw prices.
    const comparisonCandles = comparison && !!points[0].candle;
    const candles = canvas.dataset.chart === "candles" || comparisonCandles;
    const stock = candles || dailyField === "price";
    const bars = comparisonCandles ? points.map((point) => point.candle) : points;
    const candleScale = comparisonCandles ? 100 / bars[0].close : 1;

    const fields = Object.fromEntries(
      Array.from(panel.querySelectorAll("[data-readout]"), (field) => [field.dataset.readout, field]),
    );
    const latest = points.length - 1;
    const value = (point) => point[dailyField ?? "close"];
    const reference = (point) => point.reference;
    const primaryAt = (index) => value(points[index]);
    const referenceAt = (index) => reference(points[index]);
    const colors = getComputedStyle(panel);
    const chartColor = (role) => colors.getPropertyValue("--plot-" + role).trim() || colors.color;
    const averageData = panel.querySelector("script[data-chart-averages]");
    const averages = (averageData ? JSON.parse(averageData.textContent) : []).map((series, index) => ({
      offset: series.offset,
      colorRole: `average-${index + 1}`,
      readout: fields[`sma-${series.period}`],
      valueAt: (i) => series.values?.[i - series.offset],
    }));
    const stamps = points.map(dailyField || candles ? (point) => point.date : (point) => new Date(point.timestamp).toISOString());
    const markers = eventMarkers(panel, stamps);
    const controls = panel.querySelector("[data-chart-controls]");
    const zoomIn = controls.querySelector("[data-chart-zoom-in]");
    const zoomOut = controls.querySelector("[data-chart-zoom-out]");
    const resetView = controls.querySelector("[data-chart-reset]");
    const panHint = controls.querySelector("[data-chart-pan-hint]");
    let first = 0;
    let last = latest;
    let scale = visibleScale();
    let plot;
    let pointer;
    let drag;

    function visibleScale() {
      let low = Infinity;
      let high = -Infinity;
      let maxVolume = null;
      let incomplete = false;

      for (let index = first; index <= last; index++) {
        const point = points[index];
        low = Math.min(low, value(point));
        high = Math.max(high, value(point));
        if (comparison) {
          low = Math.min(low, reference(point));
          high = Math.max(high, reference(point));
        }
        for (const average of averages) {
          const averageValue = average.valueAt(index);
          if (!Number.isFinite(averageValue)) continue;
          low = Math.min(low, averageValue);
          high = Math.max(high, averageValue);
        }
        const bar = bars[index];
        if ((stock || comparison) && Number.isFinite(bar.volume)) {
          maxVolume = Math.max(maxVolume ?? 0, bar.volume);
        }
        if (!candles) continue;
        if (hasCandle(bar)) {
          low = Math.min(low, bar.low * candleScale);
          high = Math.max(high, bar.high * candleScale);
        } else {
          incomplete = true;
          if (Number.isFinite(bar.open)) {
            low = Math.min(low, bar.open * candleScale);
            high = Math.max(high, bar.open * candleScale);
          }
        }
      }

      const padding = Math.max((high - low) * 0.12 || Math.abs(high) * 0.01, precision);
      const visibleMarkers = [...markers].filter(([index]) => index >= first && index <= last);
      return {
        low: low >= 0 ? Math.max(0, low - padding) : low - padding,
        high: high + padding, maxVolume, incomplete, visibleMarkers,
      };
    }

    function readout(index) {
      const bar = bars[index];
      const stamp = stamps[index];
      fields.timestamp.dateTime = stamp;
      if (fields.volume) fields.volume.textContent = Number.isFinite(bar.volume) ? volume.format(bar.volume) : "—";
      for (const average of averages) {
        const averageValue = average.valueAt(index);
        average.readout.textContent = Number.isFinite(averageValue) ? formatAverage(averageValue) : "—";
      }
      if (fields.events) {
        const events = markers.get(index);
        fields.events.hidden = !events;
        fields.events.textContent = events?.map((event) => event.label).join(" · ") ?? "";
      }
      if (comparison) {
        fields.timestamp.textContent = stamp;
        fields.primary.textContent = returnPercent(primaryAt(index));
        fields.reference.textContent = returnPercent(referenceAt(index));
        if (!candles) return;
      } else if (dailyField) {
        fields.timestamp.textContent = stamp;
        fields[dailyField].textContent = price.format(value(bar));
        return;
      }
      fields.timestamp.textContent = candles ? stamp : stamp.slice(0, 16).replace("T", " ") + " UTC";
      for (const key of ["open", "high", "low", "close"]) {
        fields[key].textContent = Number.isFinite(bar[key]) ? price.format(bar[key]) : "—";
      }
    }

    function line(x1, y1, x2, y2) {
      context.beginPath();
      context.moveTo(x1, y1);
      context.lineTo(x2, y2);
      context.stroke();
    }

    function drawSeries(x, y, color, valueAt = primaryAt, start = first) {
      if (start > last) return;
      if (start === last) {
        drawDot(x(start), y(valueAt(start)), color, 3);
        return;
      }
      context.beginPath();
      context.moveTo(x(start), y(valueAt(start)));
      for (let i = start + 1; i <= last; i++) context.lineTo(x(i), y(valueAt(i)));
      context.strokeStyle = color;
      context.lineWidth = 2;
      context.stroke();
    }

    function candleColor(point) {
      if (!Number.isFinite(point.open)) return chartColor("no-open");
      return chartColor(point.close >= point.open ? "primary" : "loss");
    }

    function drawVolume(x, width) {
      const { maxVolume } = scale;
      if (maxVolume === null) return;
      const { left, right, bottom, volumeBottom } = plot;
      const volumeHeight = volumeBottom - bottom - 10;
      context.strokeStyle = chartColor("grid");
      context.lineWidth = 1;
      line(left, bottom + 10, right, bottom + 10);
      context.fillStyle = chartColor("muted");
      context.textAlign = "left";
      context.fillText(compact.format(maxVolume), right + 7, bottom + 20);
      if (maxVolume === 0) return;

      context.save();
      context.globalAlpha = candles ? 0.55 : 0.3;
      for (let index = first; index <= last; index++) {
        const point = bars[index];
        if (!Number.isFinite(point.volume)) continue;
        const height = point.volume / maxVolume * volumeHeight;
        context.fillStyle = candles ? candleColor(point) : chartColor("muted");
        context.fillRect(x(index) - width / 2, volumeBottom - height, width, height);
      }
      context.restore();
    }

    function drawCandles(x, axisY, width) {
      if (scale.incomplete) drawSeries(x, axisY, chartColor("incomplete"));
      const y = (price) => axisY(price * candleScale);
      for (let index = first; index <= last; index++) {
        const point = bars[index];
        const column = x(index);
        const color = candleColor(point);
        context.strokeStyle = color;
        context.lineWidth = 1;
        if (hasCandle(point)) {
          context.fillStyle = color;
          line(column, y(point.high), column, y(point.low));
          const open = y(point.open);
          const close = y(point.close);
          context.fillRect(column - width / 2, Math.min(open, close), width, Math.max(1, Math.abs(open - close)));
        } else if (Number.isFinite(point.open)) {
          line(column - width / 2, y(point.open), column, y(point.open));
          line(column, y(point.close), column + width / 2, y(point.close));
        }
      }
    }

    function drawDot(x, y, color, radius = 4) {
      context.beginPath();
      context.arc(x, y, radius, 0, Math.PI * 2);
      context.fillStyle = color;
      context.fill();
    }

    function columnAt(index) {
      const { dataLeft, dataRight } = plot;
      if (first === last) return (dataLeft + dataRight) / 2;
      return dataLeft + (index - first) * (dataRight - dataLeft) / (last - first);
    }

    function drawPriceAxis(y) {
      const { left, right, top, bottom, latestLabel } = plot;
      const { low, high } = scale;
      const target = Math.max(1, Math.floor((bottom - top) / 48));
      const interval = Math.max((high - low) / target, precision);
      const magnitude = 10 ** Math.floor(Math.log10(interval));
      const step = ([1, 2, 2.5, 5].find((factor) => factor * magnitude >= interval) ?? 10) * magnitude;
      const latestRow = latestLabel ? y(primaryAt(latest)) : Infinity;

      context.fillStyle = chartColor("muted");
      context.strokeStyle = chartColor("grid");
      context.lineWidth = 1;
      context.textAlign = "left";
      for (let tick = Math.ceil(low / step); tick <= Math.floor(high / step); tick++) {
        const value = tick * step;
        const row = y(value);
        line(left, row, right, row);
        if (Math.abs(latestRow - row) >= 16) context.fillText(price.format(value), right + 7, row + 4);
      }

      if (!latestLabel) return;
      const color = chartColor("latest");
      context.strokeStyle = color;
      context.setLineDash([5, 4]);
      line(left, latestRow, right, latestRow);
      context.setLineDash([]);
      context.fillStyle = color;
      context.beginPath();
      context.roundRect(right + 2, latestRow - 10, context.measureText(latestLabel).width + 10, 20, 4);
      context.fill();
      context.fillStyle = "#fff";
      context.fillText(latestLabel, right + 7, latestRow + 4);
    }

    function draw() {
      if (!plot) return;
      const primaryColor = chartColor("primary");
      const referenceColor = chartColor("reference");
      const { width, height, left, top, right, bottom, volumeBottom, slot } = plot;
      const { low, high, visibleMarkers } = scale;
      const span = last - first;
      const barWidth = candles ? clamp(slot * 0.72, 1, 12) : Math.min(slot * 0.8, 48);
      const volumeWidth = monthRange ? slot - Math.min(2, slot / 8) : barWidth;
      const x = columnAt;
      const y = (value) => bottom - (value - low) * (bottom - top) / (high - low);
      context.clearRect(0, 0, width, height);
      context.font = axisFont;
      drawPriceAxis(y);
      context.fillStyle = chartColor("muted");
      drawTimeAxis(x, span);

      drawVolume(x, volumeWidth);
      if (candles) drawCandles(x, y, barWidth);
      else drawSeries(x, y, primaryColor);
      if (comparison) {
        context.setLineDash([5, 3]);
        drawSeries(x, y, referenceColor, referenceAt);
        context.setLineDash([]);
      }
      for (const average of averages) {
        drawSeries(x, y, chartColor(average.colorRole), average.valueAt, Math.max(first, average.offset));
      }

      context.textAlign = "center";
      for (const [index, events] of visibleMarkers) {
        const row = volumeBottom + 11;
        context.beginPath();
        context.arc(x(index), row, 7, 0, Math.PI * 2);
        context.fillStyle = chartColor("marker");
        context.fill();
        context.fillStyle = chartColor("marker-text");
        context.fillText(events.length === 1 ? events[0].marker : "+", x(index), row + 4);
      }

      if (pointer || !span) {
        const cursor = pointer ?? { index: first };
        const column = x(cursor.index);
        if (pointer) {
          context.strokeStyle = chartColor("crosshair");
          context.lineWidth = 1;
          context.setLineDash([4, 4]);
          line(column, top, column, volumeBottom);
          line(left, cursor.row, right, cursor.row);
          context.setLineDash([]);
        }
        const point = points[cursor.index];
        drawDot(column, y(value(point)), primaryColor);
        if (comparison) drawDot(column, y(reference(point)), referenceColor);
        for (const average of averages) {
          const averageValue = average.valueAt(cursor.index);
          if (Number.isFinite(averageValue)) drawDot(column, y(averageValue), chartColor(average.colorRole), 3);
        }
      }
    }

    function calendarLabels(weekly, yearly) {
      const { left, right, height } = plot;
      const ticks = [];
      const boundaries = [];
      let period;
      let boundary;
      for (let index = first; index <= last; index++) {
        const stamp = stamps[index].slice(0, 10);
        const year = stamp.slice(0, 4);
        const month = stamp.slice(0, 7);
        const date = weekly ? new Date(stamp) : null;
        // ISO dates start at midnight UTC. Group weeks from Monday.
        const key = weekly ? date.getTime() - (date.getUTCDay() + 6) % 7 * dayMillis : yearly ? year : month;
        if (key !== period) {
          const label = weekly ? String(date.getUTCDate()) : yearly ? year : monthName.format(Date.parse(stamp));
          ticks.push({ index, label });
          period = key;
        }
        const group = weekly ? month : year;
        if (!yearly && group !== boundary) {
          const label = weekly ? `${monthName.format(date)} ’${year.slice(-2)}` : year;
          boundaries.push({ index, label });
          boundary = group;
        }
      }

      const labels = [];
      function place(candidates, row, step = 1) {
        let edge = left - 8;
        for (let i = 0; i < candidates.length; i += step) {
          const { index, label } = candidates[i];
          const width = context.measureText(label).width;
          if (width > right - left) continue;
          const start = clamp(columnAt(index) - width / 2, left, right - width);
          if (start < edge + 8) continue;
          labels.push({ label, start, row });
          edge = start + width;
        }
      }

      const step = yearly ? Math.ceil(ticks.length * (context.measureText(ticks[0].label).width + 8) / (right - left)) : 1;
      place(ticks, height - (yearly ? 8 : 22), step);
      place(boundaries, height - 8);
      return labels;
    }

    function drawTimeAxis(x, span) {
      const { width, height, left, right, timeLabels } = plot;
      if (timeLabels) {
        context.textAlign = "left";
        for (const { label, start, row } of timeLabels) context.fillText(label, start, row);
        return;
      }
      const sameDay = stamps[first].slice(0, 10) === stamps[last].slice(0, 10);
      const labelAt = (index) => {
        const stamp = stamps[index];
        if (sameDay) return stamp.slice(11, 16);
        if (width >= 510) return stamp.slice(5, 16).replace("T", " ");
        return stamp.slice(0, 10);
      };
      const row = height - 8;
      if (!span) {
        context.textAlign = "center";
        context.fillText(labelAt(first), x(first), row);
        return;
      }

      const start = labelAt(first);
      const end = labelAt(last);
      const startEdge = left + context.measureText(start).width;
      const endEdge = right - context.measureText(end).width;
      context.textAlign = "right";
      context.fillText(end, right, row);
      if (startEdge + 8 > endEdge) return;

      context.textAlign = "left";
      context.fillText(start, left, row);
      const mid = Math.floor((first + last) / 2);
      const midLabel = labelAt(mid);
      const half = context.measureText(midLabel).width / 2;
      const center = x(mid);
      if (center - half >= startEdge + 8 && center + half <= endEdge - 8) {
        context.textAlign = "center";
        context.fillText(midLabel, center, row);
      }
    }

    function resetReadout() {
      pointer = undefined;
      readout(last);
      draw();
    }

    function layout(width, height) {
      const days = (Date.parse(stamps[last].slice(0, 10)) - Date.parse(stamps[first].slice(0, 10))) / dayMillis;
      const yearly = days > 550;
      const axisHeight = intraday || yearly ? 26 : 40;
      const volumeBottom = height - axisHeight - (scale.visibleMarkers.length ? 17 : 0);
      const bottom = volumeBottom - (scale.maxVolume === null ? 0 : Math.min(104, height * 0.26));
      context.font = axisFont;
      const latestLabel = stock && last === latest ? price.format(primaryAt(latest)) : "";
      const gutter = Math.max(76, ...[latestLabel, price.format(scale.low), price.format(scale.high)]
        .map((label) => context.measureText(label).width + 16));
      const left = 10;
      const right = Math.max(14, width - gutter);
      const slot = (right - left) / (last - first + 1);
      const inset = monthRange && scale.maxVolume > 0 ? slot / 2 : 0;
      plot = {
        width, height, left, right, dataLeft: left + inset, dataRight: right - inset,
        top: 15, bottom, volumeBottom, latestLabel, slot,
      };
      if (!intraday) plot.timeLabels = calendarLabels(days <= 45, yearly);
    }

    function resize() {
      const { width, height } = canvas.getBoundingClientRect();
      if (width < 90 || height < 60) return;
      const dpr = window.devicePixelRatio || 1;
      const pixelWidth = Math.round(width * dpr);
      const pixelHeight = Math.round(height * dpr);
      if (plot?.width === width && plot.height === height &&
          canvas.width === pixelWidth && canvas.height === pixelHeight) return;

      if (canvas.width !== pixelWidth) canvas.width = pixelWidth;
      if (canvas.height !== pixelHeight) canvas.height = pixelHeight;
      context.setTransform(pixelWidth / width, 0, 0, pixelHeight / height, 0, 0);
      layout(width, height);
      resetReadout();
    }

    function updateControls() {
      const span = last - first;
      const zoomed = span < latest;
      zoomIn.setAttribute("aria-disabled", String(span <= 1));
      zoomOut.setAttribute("aria-disabled", String(!zoomed));
      resetView.setAttribute("aria-disabled", String(!zoomed));
      panHint.hidden = !zoomed;
      canvas.toggleAttribute("data-chart-pannable", zoomed);
    }

    function setView(start, span) {
      const nextFirst = clamp(start, 0, latest - span);
      const nextLast = nextFirst + span;
      if (nextFirst === first && nextLast === last) return;
      first = nextFirst;
      last = nextLast;
      scale = visibleScale();
      updateControls();
      if (plot) layout(plot.width, plot.height);
      resetReadout();
    }

    function zoom(inward, anchor = 0.5) {
      const span = last - first;
      const nextSpan = inward ? Math.max(1, Math.floor(span / 2)) : Math.min(latest, span * 2);
      setView(first + Math.round(anchor * (span - nextSpan)), nextSpan);
    }

    function positionAt(clientX) {
      if (first === last) return 0.5;
      const { left } = canvas.getBoundingClientRect();
      return clamp((clientX - left - plot.dataLeft) / (plot.dataRight - plot.dataLeft), 0, 1);
    }

    function stopPan(event) {
      if (event.pointerId !== drag?.id) return;
      drag = undefined;
      canvas.removeAttribute("data-chart-panning");
      resetReadout();
    }

    const listeners = new AbortController();
    const { signal } = listeners;
    if (latest > 1) {
      controls.hidden = false;
      canvas.tabIndex = 0;
      canvas.setAttribute("aria-description", "Use the arrow keys to pan, plus or minus to zoom, and Home to reset.");
      updateControls();
      zoomIn.addEventListener("click", () => zoom(true), { signal });
      zoomOut.addEventListener("click", () => zoom(false), { signal });
      resetView.addEventListener("click", () => setView(0, latest), { signal });
      canvas.addEventListener("wheel", (event) => {
        if (!plot || !event.altKey || !event.deltaY) return;
        event.preventDefault();
        zoom(event.deltaY < 0, positionAt(event.clientX));
      }, { passive: false, signal });
      canvas.addEventListener("keydown", (event) => {
        const span = last - first;
        const step = Math.max(1, Math.round(span / 4));
        switch (event.key) {
          case "ArrowLeft": setView(first - step, span); break;
          case "ArrowRight": setView(first + step, span); break;
          case "+": zoom(true); break;
          case "-": zoom(false); break;
          case "Home": setView(0, latest); break;
          default: return;
        }
        event.preventDefault();
      }, { signal });
      canvas.addEventListener("pointerdown", (event) => {
        if (!plot || drag || event.button !== 0 || last - first === latest) return;
        canvas.setPointerCapture(event.pointerId);
        drag = { id: event.pointerId, x: event.clientX, first };
        canvas.setAttribute("data-chart-panning", "");
        resetReadout();
      }, { signal });
      for (const type of ["pointerup", "pointercancel", "lostpointercapture"]) {
        canvas.addEventListener(type, stopPan, { signal });
      }
    }
    canvas.addEventListener("pointermove", (event) => {
      if (!plot) return;
      const span = last - first;
      if (drag) {
        if (event.pointerId === drag.id) {
          const shift = Math.round((drag.x - event.clientX) * span / (plot.dataRight - plot.dataLeft));
          setView(drag.first + shift, span);
        }
        return;
      }
      const { top } = canvas.getBoundingClientRect();
      pointer = {
        index: first + Math.round(positionAt(event.clientX) * span),
        row: clamp(event.clientY - top, plot.top, plot.bottom),
      };
      readout(pointer.index);
      draw();
    }, { signal });
    canvas.addEventListener("pointerleave", resetReadout, { signal });
    canvas.addEventListener("pointercancel", resetReadout, { signal });
    window.addEventListener("resize", resize, { signal });
    const observer = new ResizeObserver(resize);
    observer.observe(canvas);
    resize();
    return () => {
      observer.disconnect();
      listeners.abort();
      canvas.removeAttribute("data-chart-panning");
    };
  }

  function eventMarkers(panel, stamps) {
    const markers = new Map();
    const data = panel.querySelector("script[data-chart-events]");
    if (!data) return markers;

    const days = stamps.map((stamp) => stamp.slice(0, 10));
    for (const event of JSON.parse(data.textContent)) {
      if (event.date < days[0] || event.date > days.at(-1)) continue;
      let first = 0;
      let last = days.length - 1;
      while (first < last) {
        const middle = Math.floor((first + last) / 2);
        if (days[middle] < event.date) first = middle + 1;
        else last = middle;
      }
      if (!markers.has(first)) markers.set(first, []);
      markers.get(first).push(event);
    }
    return markers;
  }

  customElements.define("price-chart", class extends HTMLElement {
    #disconnect;

    connectedCallback() {
      queueMicrotask(() => {
        if (!this.isConnected || this.#disconnect) return;
        const canvas = this.querySelector("canvas[data-chart]");
        const data = this.querySelector("script[data-chart-points]");
        if (canvas && data) this.#disconnect = connectChart(this, canvas, data);
      });
    }

    disconnectedCallback() {
      this.#disconnect?.();
      this.#disconnect = undefined;
    }
  });
})();
