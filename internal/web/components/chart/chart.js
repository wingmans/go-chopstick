(() => {
  const volume = new Intl.NumberFormat("en-US");
  const compact = new Intl.NumberFormat("en-US", { notation: "compact", maximumFractionDigits: 1 });
  const percent = new Intl.NumberFormat("en-US", {
    style: "percent", signDisplay: "exceptZero", minimumFractionDigits: 2, maximumFractionDigits: 2,
  });
  const returnPercent = (indexValue) => percent.format(indexValue / 100 - 1);
  const hasCandle = (point) => Number.isFinite(point.open) && Number.isFinite(point.high) && Number.isFinite(point.low);
  const clamp = (value, min, max) => Math.max(min, Math.min(value, max));

  function connectChart(panel, canvas, data) {
    const forex = canvas.dataset.chart === "forex";
    const intraday = canvas.dataset.chart === "intraday";
    const candles = canvas.dataset.chart === "candles";
    const comparison = canvas.dataset.chart === "comparison";
    const dailyField = { forex: "rate", price: "price", comparison: "primary" }[canvas.dataset.chart];
    const digits = forex ? 4 : 2;
    const price = new Intl.NumberFormat("en-US", {
      minimumFractionDigits: digits,
      maximumFractionDigits: digits,
    });
    const formatAverage = comparison ? returnPercent : (value) => price.format(value);
    const context = canvas.getContext("2d");
    if (!context) return;
    let points;
    try {
      points = JSON.parse(data.textContent);
    } catch {
      return;
    }
    if (!Array.isArray(points) || !points.length) return;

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
        if (!candles) continue;
        if (hasCandle(point)) {
          low = Math.min(low, point.low);
          high = Math.max(high, point.high);
        } else {
          incomplete = true;
          if (Number.isFinite(point.open)) {
            low = Math.min(low, point.open);
            high = Math.max(high, point.open);
          }
        }
        if (Number.isFinite(point.volume)) maxVolume = Math.max(maxVolume ?? 0, point.volume);
      }

      const padding = (high - low) * 0.12 || Math.max(Math.abs(high) * 0.01, 10 ** -digits);
      const visibleMarkers = [...markers].filter(([index]) => index >= first && index <= last);
      return { low: low - padding, high: high + padding, maxVolume, incomplete, visibleMarkers };
    }

    function readout(index) {
      const bar = points[index];
      const stamp = stamps[index];
      fields.timestamp.dateTime = stamp;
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
        fields.primary.textContent = returnPercent(value(bar));
        fields.reference.textContent = returnPercent(reference(bar));
        return;
      }
      if (dailyField) {
        fields.timestamp.textContent = stamp;
        fields[dailyField].textContent = price.format(value(bar));
        return;
      }
      fields.timestamp.textContent = candles ? stamp : stamp.slice(0, 16).replace("T", " ") + " UTC";
      for (const key of ["open", "high", "low", "close"]) {
        fields[key].textContent = Number.isFinite(bar[key]) ? price.format(bar[key]) : "—";
      }
      fields.volume.textContent = Number.isFinite(bar.volume) ? volume.format(bar.volume) : "—";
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

    function drawCandles(x, y, primaryColor) {
      const { incomplete, maxVolume } = scale;
      if (incomplete) drawSeries(x, y, chartColor("incomplete"));
      const { left, right, bottom, volumeBottom } = plot;
      const width = clamp((right - left) * 0.72 / (last - first + 1), 1, 12);
      const volumeHeight = volumeBottom - bottom - 10;
      if (maxVolume !== null) {
        context.strokeStyle = chartColor("grid");
        context.lineWidth = 1;
        line(left, bottom + 10, right, bottom + 10);
        context.fillStyle = chartColor("muted");
        context.textAlign = "left";
        context.fillText(compact.format(maxVolume), right + 7, bottom + 20);
      }

      const noOpenColor = chartColor("no-open");
      const lossColor = chartColor("loss");
      for (let index = first; index <= last; index++) {
        const point = points[index];
        const column = x(index);
        const color = !Number.isFinite(point.open) ? noOpenColor : point.close >= point.open ? primaryColor : lossColor;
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
        if (maxVolume > 0 && Number.isFinite(point.volume)) {
          const height = point.volume / maxVolume * volumeHeight;
          context.save();
          context.globalAlpha = 0.55;
          context.fillStyle = color;
          context.fillRect(column - width / 2, volumeBottom - height, width, height);
          context.restore();
        }
      }
    }

    function drawDot(x, y, color, radius = 4) {
      context.beginPath();
      context.arc(x, y, radius, 0, Math.PI * 2);
      context.fillStyle = color;
      context.fill();
    }

    function draw() {
      if (!plot) return;
      const primaryColor = chartColor("primary");
      const referenceColor = chartColor("reference");
      const { width, height, left, top, right, bottom, volumeBottom } = plot;
      const { low, high, visibleMarkers } = scale;
      const span = last - first;
      const x = (index) => span ? left + (index - first) * (right - left) / span : (left + right) / 2;
      const y = (value) => bottom - (value - low) * (bottom - top) / (high - low);
      context.clearRect(0, 0, width, height);
      context.font = "11px system-ui, sans-serif";
      context.fillStyle = chartColor("muted");
      context.strokeStyle = chartColor("grid");
      context.lineWidth = 1;
      context.textAlign = "left";
      for (let tick = 0; tick <= 4; tick++) {
        const rate = low + tick * (high - low) / 4;
        const row = y(rate);
        line(left, row, right, row);
        context.fillText(price.format(rate), right + 7, row + 4);
      }
      drawTimeAxis(x, span);

      if (candles) drawCandles(x, y, primaryColor);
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

    function drawTimeAxis(x, span) {
      const { width, height, left, right } = plot;
      const sameDay = stamps[first].slice(0, 10) === stamps[last].slice(0, 10);
      const labelAt = (index) => {
        const stamp = stamps[index];
        if (intraday && sameDay) return stamp.slice(11, 16);
        if (intraday && width >= 510) return stamp.slice(5, 16).replace("T", " ");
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
      const volumeBottom = height - (scale.visibleMarkers.length ? 43 : 26);
      const bottom = volumeBottom - (scale.maxVolume === null ? 0 : Math.min(104, height * 0.26));
      plot = { width, height, left: 10, top: 15, right: width - 76, bottom, volumeBottom };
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
      const { left } = canvas.getBoundingClientRect();
      return clamp((clientX - left - plot.left) / (plot.right - plot.left), 0, 1);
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
          const shift = Math.round((drag.x - event.clientX) * span / (plot.right - plot.left));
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
