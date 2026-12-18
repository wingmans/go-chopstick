(() => {
  const observers = new Set();
  window.ResizeObserver = class extends ResizeObserver {
    observe(target, options) {
      super.observe(target, options);
      if (target instanceof HTMLCanvasElement) observers.add(this);
    }

    disconnect() {
      observers.delete(this);
      super.disconnect();
    }
  };

  const canvasText = new WeakMap();
  const volumeBars = new WeakMap();
  const context = CanvasRenderingContext2D.prototype;
  const { clearRect, fillText, fillRect } = context;
  context.clearRect = function (...args) {
    canvasText.set(this.canvas, []);
    volumeBars.set(this.canvas, []);
    return clearRect.apply(this, args);
  };
  context.fillText = function (text, x, y, ...args) {
    canvasText.get(this.canvas)?.push({ text, x, y, width: this.measureText(text).width, color: this.fillStyle });
    return fillText.call(this, text, x, y, ...args);
  };
  context.fillRect = function (x, y, width, height) {
    if (this.globalAlpha < 1 && height > 0) volumeBars.get(this.canvas)?.push(height);
    return fillRect.call(this, x, y, width, height);
  };

  function assert(condition, message) {
    if (!condition) throw Error(message);
  }

  function readout(chart, expected) {
    for (const [name, value] of Object.entries(expected)) {
      const shown = chart.querySelector(`[data-readout="${name}"]`)?.textContent;
      assert(shown === value, `${name}: expected ${value}, saw ${shown}`);
    }
  }

  function hover(canvas, fraction) {
    const { left, top, width } = canvas.getBoundingClientRect();
    canvas.dispatchEvent(new PointerEvent("pointermove", {
      clientX: left + width * fraction,
      clientY: top + 70,
    }));
  }

  function pixels(canvas) {
    const { width, height } = canvas;
    const { data } = canvas.getContext("2d").getImageData(0, 0, width, height);
    return new Uint32Array(data.buffer);
  }

  function crosshairLines(canvas) {
    const { width, height } = canvas;
    const { data } = canvas.getContext("2d").getImageData(0, 0, width, height);
    const columns = new Uint32Array(width);
    const rows = new Uint32Array(height);
    for (let i = 0; i < data.length; i += 4) {
      // Count the cursor stroke, allowing for antialiasing.
      if (data[i + 3] < 96 || Math.abs(data[i] - 87) > 3 ||
          Math.abs(data[i + 1] - 117) > 3 || Math.abs(data[i + 2] - 119) > 3) continue;
      const pixel = i / 4;
      columns[pixel % width]++;
      rows[Math.floor(pixel / width)]++;
    }
    return {
      horizontal: rows.some((count) => count > width / 5),
      vertical: columns.some((count) => count > height / 5),
    };
  }

  function coloredPixels(canvas, from, to) {
    const top = Math.floor(canvas.height * from);
    const height = Math.floor(canvas.height * to) - top;
    const { data } = canvas.getContext("2d").getImageData(0, top, canvas.width, height);
    let count = 0;
    for (let i = 0; i < data.length; i += 4) {
      const r = data[i], g = data[i + 1], b = data[i + 2];
      if (data[i + 3] > 50 && Math.max(r, g, b) - Math.min(r, g, b) > 80) count++;
    }
    return count;
  }

  async function until(check, message) {
    for (let attempt = 0; attempt < 60; attempt++) {
      if (check()) return;
      await new Promise((resolve) => setTimeout(resolve, 16));
    }
    throw Error(message);
  }

  function wheel(canvas, fraction, deltaY, altKey) {
    const { left, width } = canvas.getBoundingClientRect();
    const event = new WheelEvent("wheel", {
      clientX: left + width * fraction, deltaY, altKey, cancelable: true,
    });
    canvas.dispatchEvent(event);
    return event.defaultPrevented;
  }

  function checkNavigation(daily, candles, forex) {
    const canvas = daily.querySelector("canvas");
    const zoomIn = daily.querySelector("[data-chart-zoom-in]");
    const zoomOut = daily.querySelector("[data-chart-zoom-out]");
    const resetView = daily.querySelector("[data-chart-reset]");
    assert(forex.querySelector("[data-chart-controls]").hidden, "a two-point chart cannot zoom");
    assert(zoomOut.getAttribute("aria-disabled") === "true", "chart should initially fit its range");
    assert(!wheel(canvas, 0.01, -100, false), "ordinary scrolling should reach the page");
    readout(daily, { timestamp: "2026-11-17", volume: "3,000,000" });
    assert(volumeBars.get(canvas).length === 1, "the line chart should draw its reported daily volume");
    const axis = canvasText.get(canvas);
    const badge = axis.find(({ text, color }) => text === "355.58" && color === "#ffffff");
    assert(badge, "the right axis should mark the last stored close");
    assert(axis.some(({ text, x }) => text === "320.00" && x === badge.x), "price ticks should use round steps");
    assert(axis.every(({ x, y, color }) => x !== badge.x || color === badge.color || Math.abs(y - badge.y) >= 16),
      "price ticks and the last close badge should not overlap");

    zoomIn.click();
    readout(daily, { timestamp: "2026-11-13", price: "351.00", volume: "—" });
    assert(!canvasText.get(canvas).some(({ text }) => text === "355.58"), "offscreen latest close still showed a badge");
    assert(volumeBars.get(canvas).length === 0, "offscreen volume still showed on the line chart");
    hover(canvas, 0.01);
    readout(daily, { timestamp: "2026-11-09", price: "348.00" });
    canvas.dispatchEvent(new PointerEvent("pointerleave"));
    readout(daily, { timestamp: "2026-11-13" });

    readout(forex, { timestamp: "2026-11-17", rate: "1.0921" });

    const { left, width } = canvas.getBoundingClientRect();
    let captured;
    // Synthetic PointerEvents do not register active pointers in Chrome.
    canvas.setPointerCapture = (id) => { captured = id; };
    const pointer = (type, fraction) => canvas.dispatchEvent(new PointerEvent(type, {
      clientX: left + width * fraction, pointerId: 1, button: 0,
    }));
    pointer("pointerdown", 0.5);
    assert(captured === 1, "drag must capture the active pointer");
    pointer("pointermove", 1.5);
    readout(daily, { timestamp: "2026-11-11" });
    pointer("pointermove", -0.5);
    readout(daily, { timestamp: "2026-11-17" });
    pointer("pointerup", -0.5);
    delete canvas.setPointerCapture;
    hover(canvas, 0.01);
    readout(daily, { timestamp: "2026-11-11" });

    canvas.focus({ preventScroll: true });
    canvas.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowLeft" }));
    readout(daily, { timestamp: "2026-11-16" });
    zoomOut.click();
    hover(canvas, 0.01);
    readout(daily, { timestamp: "2026-11-05" });
    canvas.dispatchEvent(new PointerEvent("pointerleave"));
    readout(daily, { timestamp: "2026-11-17" });

    assert(wheel(canvas, 0.99, -100, true), "modifier-wheel should zoom around the pointer");
    hover(canvas, 0.01);
    readout(daily, { timestamp: "2026-11-11" });
    resetView.click();
    hover(canvas, 0.01);
    readout(daily, { timestamp: "2026-11-05" });
    canvas.dispatchEvent(new PointerEvent("pointerleave"));
    readout(daily, { timestamp: "2026-11-17" });

    const candleCanvas = candles.querySelector("canvas");
    wheel(candleCanvas, 0.01, -100, true);
    readout(candles, { timestamp: "2026-11-13", open: "342.00", volume: "—", events: "" });
    assert(volumeBars.get(candleCanvas).length === 0, "volume from outside the visible window leaked");
    wheel(candleCanvas, 0.5, -100, true);
    assert(candles.querySelector("[data-chart-zoom-in]").getAttribute("aria-disabled") === "true",
      "chart should stop zooming with two observations left");
    candleCanvas.dispatchEvent(new KeyboardEvent("keydown", { key: "Home" }));
    readout(candles, { timestamp: "2026-11-17", events: "2:1 split" });
  }

  async function checkCalendar(chart) {
    const canvas = chart.querySelector("canvas");
    const height = canvas.getBoundingClientRect().height;
    const labels = (offset) => canvasText.get(canvas).filter(({ y }) => Math.abs(y - (height - offset)) < 0.01);
    const names = (offset) => labels(offset).map(({ text }) => text);

    const wide = names(8);
    assert(wide.includes("2004") && wide.length > 4 && wide.every((text) => /^\d{4}$/.test(text)),
      `MAX should label years: ${wide}`);

    chart.parentElement.style.width = "310px";
    await until(() => canvas.width === 620, "calendar did not resize");
    const narrow = labels(8);
    assert(narrow.length < wide.length && narrow.length > 1, "narrow calendar should label fewer years");
    assert(narrow.every(({ x, width }, index) => !index || x >= narrow[index - 1].x + narrow[index - 1].width + 8),
      "calendar labels should have space between them");

    chart.parentElement.style.width = "720px";
    window.dispatchEvent(new Event("resize"));
    await until(() => canvas.width === 1440, "calendar did not return to full size");
    for (let i = 0; i < 4; i++) wheel(canvas, 0.99, -100, true);
    const months = names(22);
    assert(months.includes("Dec") && months.includes("Jan") && names(8).includes("2024"),
      `a year of history should label months and the new year: ${months}`);

    for (let i = 0; i < 4; i++) wheel(canvas, 0.99, -100, true);
    const days = names(22);
    assert(days.includes("2") && days.includes("8") && names(8).includes("Jan ’24"),
      `weekly labels should start on Tuesday after New Year's and Monday the next week: ${days}`);
  }

  function countColor(canvas, red, green, blue) {
    const { data } = canvas.getContext("2d").getImageData(0, 0, canvas.width, canvas.height);
    let count = 0;
    for (let i = 0; i < data.length; i += 4) {
      if (data[i] === red && data[i + 1] === green && data[i + 2] === blue && data[i + 3] === 255) count++;
    }
    return count;
  }

  function checkAverages(chart) {
    const canvas = chart.querySelector("canvas");
    assert(countColor(canvas, 37, 99, 235) > 100, "SMA 2 line did not draw");
    assert(countColor(canvas, 146, 64, 14) > 100, "SMA 3 line did not draw");
    assert(countColor(canvas, 66, 93, 107) === 0, "SMA without enough history drew a line");
    hover(canvas, 0.01);
    readout(chart, { "sma-2": "—", "sma-3": "—", "sma-200": "—" });
    hover(canvas, 0.425);
    readout(chart, { timestamp: "2026-11-11", "sma-2": "348.50", "sma-3": "348.33", "sma-200": "—" });
    canvas.dispatchEvent(new PointerEvent("pointerleave"));
    readout(chart, { timestamp: "2026-11-17", "sma-3": "353.55" });
  }

  function checkComparison(chart) {
    const canvas = chart.querySelector("canvas");
    assert(countColor(canvas, 8, 126, 113) > 100, "primary line did not draw");
    assert(countColor(canvas, 124, 63, 152) > 100, "reference line did not draw");
    assert(countColor(canvas, 37, 99, 235) > 100, "primary moving average did not draw");
    assert(volumeBars.get(canvas).length === 3, "expected three positive volume bars for the primary stock");
    readout(chart, { timestamp: "2026-11-16", primary: "+20.00%", reference: "-15.00%", "sma-2": "+7.50%", volume: "1,400" });
    hover(canvas, 0.01);
    readout(chart, { timestamp: "2026-11-10", primary: "0.00%", reference: "0.00%", "sma-2": "—", volume: "—" });
    hover(canvas, 0.5);
    readout(chart, { timestamp: "2026-11-12", primary: "+10.00%", reference: "-5.00%", "sma-2": "+7.50%", volume: "1,200" });
    chart.querySelector("[data-chart-zoom-in]").click();
    hover(canvas, 0.01);
    readout(chart, { timestamp: "2026-11-11", primary: "+5.00%", reference: "-10.00%", "sma-2": "+2.50%", volume: "0" });
    canvas.dispatchEvent(new PointerEvent("pointerleave"));
    readout(chart, { timestamp: "2026-11-13", primary: "-5.00%", reference: "+5.00%" });
  }

  window.addEventListener("load", async () => {
    const result = document.getElementById("result");
    try {
      const stockHost = document.getElementById("stock");
      const stock = stockHost.querySelector("price-chart");
      const forex = document.querySelector("#forex price-chart");
      const daily = document.querySelector("#daily price-chart");
      const candles = document.querySelector("#candles price-chart");
      const stockCanvas = stock.querySelector("canvas");
      const forexCanvas = forex.querySelector("canvas");
      const dailyCanvas = daily.querySelector("canvas");
      const candleCanvas = candles.querySelector("canvas");
      const latest = {
        timestamp: "2026-11-17 19:32 UTC",
        open: "107.00", high: "112.00", low: "106.00", close: "110.00", volume: "3,600",
      };
      const first = {
        timestamp: "2026-11-17 19:30 UTC",
        open: "101.00", high: "104.00", low: "99.00", close: "102.00", volume: "1,200",
      };
      const lastRate = { timestamp: "2026-11-17", rate: "1.0921" };
      const lastPrice = { timestamp: "2026-11-17", price: "355.58", volume: "3,000,000" };

      assert(devicePixelRatio === 2, "browser fixture must run at DPR 2");
      const chartCount = document.querySelectorAll("price-chart").length;
      assert(observers.size === chartCount, "each chart must have its own observer");
      assert(stockCanvas.width === 960, "canvas backing width should be twice its CSS width");
      readout(stock, latest);
      readout(forex, lastRate);
      readout(daily, lastPrice);
      assert(daily.querySelector("[aria-current=true]").textContent === "1Y", "chart range selection was lost");
      daily.querySelector("nav a").click();
      assert(location.hash === "#month", "chart range needs a working native navigation link");

      hover(stockCanvas, 0.01);
      readout(stock, first);
      readout(forex, lastRate);
      hover(stockCanvas, 0.5);
      readout(stock, { timestamp: "2026-11-17 19:31 UTC", close: "107.00" });
      const hovered = crosshairLines(stockCanvas);
      assert(hovered.horizontal, "horizontal crosshair did not draw");
      assert(hovered.vertical, "vertical crosshair did not draw");
      stockCanvas.dispatchEvent(new PointerEvent("pointerleave"));
      readout(stock, latest);
      const reset = crosshairLines(stockCanvas);
      assert(!reset.horizontal && !reset.vertical, "crosshair remained after pointer leave");

      hover(forexCanvas, 0.01);
      readout(forex, { timestamp: "2026-11-16", rate: "1.0837" });
      readout(stock, latest);
      forexCanvas.dispatchEvent(new PointerEvent("pointercancel"));
      readout(forex, lastRate);

      hover(dailyCanvas, 0.01);
      readout(daily, { timestamp: "2026-11-05", price: "300.00" });
      readout(stock, latest);
      dailyCanvas.dispatchEvent(new PointerEvent("pointerleave"));
      readout(daily, lastPrice);

      assert(coloredPixels(candleCanvas, 0.1, 0.55) > 50, "candle bodies did not draw in the price panel");
      assert(coloredPixels(candleCanvas, 0.67, 0.83) > 50, "volume bars did not draw below the prices");
      assert(coloredPixels(candleCanvas, 0.49, 0.60) > 6, "opening tick below the other prices did not draw");
      assert(coloredPixels(candleCanvas, 0.42, 0.47) === 0, "the open and close ticks should be separate");
      hover(candleCanvas, 0.01);
      readout(candles, { timestamp: "2026-11-12", open: "—", high: "—", low: "—", close: "350.00", volume: "—", events: "" });
      hover(candleCanvas, 0.29);
      readout(candles, { timestamp: "2026-11-13", open: "342.00", high: "—", low: "—", close: "350.00", volume: "—", events: "" });
      hover(candleCanvas, 0.5);
      readout(candles, {
        timestamp: "2026-11-16", open: "356.00", high: "359.00", low: "352.00",
        close: "354.07", volume: "2,000,000", events: "Dividend 0.25 USD",
      });
      candleCanvas.dispatchEvent(new PointerEvent("pointerleave"));
      readout(candles, { timestamp: "2026-11-17", events: "2:1 split" });
      readout(daily, lastPrice);

      checkAverages(daily);
      checkNavigation(daily, candles, forex);
      checkComparison(document.querySelector("#comparison price-chart"));
      const mixed = document.querySelector("#comparison-candles price-chart");
      const mixedCanvas = mixed.querySelector("canvas");
      assert(countColor(mixedCanvas, 185, 28, 28) > 100, "primary candles did not draw");
      assert(countColor(mixedCanvas, 124, 63, 152) > 100, "comparison line missing over candles");
      assert(volumeBars.get(mixedCanvas).length === 5, "primary volume bars missing");
      readout(mixed, { primary: "+20.00%", reference: "-15.00%", close: "48.00", volume: "1,004" });
      hover(mixedCanvas, 0.5);
      readout(mixed, { primary: "+10.00%", reference: "-5.00%", open: "46.00", high: "47.00",
        low: "43.00", close: "44.00", volume: "1,002", "sma-2": "+7.50%" });
      await checkCalendar(document.querySelector("#calendar price-chart"));

      daily.querySelector("[data-chart-zoom-in]").click();
      daily.parentElement.style.setProperty("--price-chart-primary", "#ac146d");
      daily.parentElement.style.width = "400px";
      daily.style.setProperty("--price-chart-height", "280px");
      stockHost.style.width = "340px";
      window.dispatchEvent(new Event("resize"));
      await until(() => stockCanvas.width === 680 && dailyCanvas.width === 800 && dailyCanvas.height === 560,
        "canvases did not resize their backing buffers to the container");
      assert(countColor(dailyCanvas, 172, 20, 109) > 0,
        "chart did not draw with the color inherited from its host");
      hover(dailyCanvas, 0.01);
      readout(daily, { timestamp: "2026-11-09", price: "348.00" });
      assert(forexCanvas.width === 960, "resizing the stock chart changed the forex canvas");
      const beforeReplacement = pixels(stockCanvas);

      hover(stockCanvas, 0.01);
      const replacement = stock.cloneNode(true);
      const script = replacement.querySelector("script[data-chart-points]");
      const bars = JSON.parse(script.textContent);
      bars[1].close = 104;
      script.textContent = JSON.stringify(bars);
      stock.replaceWith(replacement);
      await until(() => observers.size === chartCount, "replacement chart did not attach exactly once");
      readout(replacement, latest);
      const replacementCanvas = replacement.querySelector("canvas");
      assert(replacementCanvas.width === 680, "replacement canvas did not size to its container");
      const afterReplacement = pixels(replacementCanvas);
      let changed = 0;
      for (let i = 0; i < afterReplacement.length; i++) {
        if (afterReplacement[i] !== beforeReplacement[i]) changed++;
      }
      assert(changed > replacementCanvas.width, "new closing prices did not change the drawn line");
      hover(replacementCanvas, 0.5);
      readout(replacement, { close: "104.00" });
      readout(stock, first);
      assert(observers.size === chartCount, "chart replacement leaked an observer");

      replacement.remove();
      assert(observers.size === chartCount - 1, "removing a chart did not disconnect its observer");
      hover(replacementCanvas, 0);
      readout(replacement, { close: "104.00" });
      readout(forex, lastRate);
      result.textContent = "passed";
    } catch (error) {
      result.textContent = error.stack ?? String(error);
    }
  });
})();
