/* fabry-fp 前端：所有数值结果都来自后端 /api/*，前端只负责发请求与画图。 */
"use strict";

const $ = (id) => document.getElementById(id);

const form = {
  lengthM() { return Number($("length_mm").value) * 1e-3; },
  index() { return Number($("index").value); },
  reflectivity() { return Number($("reflectivity").value); },
  absorption() { return Number($("absorption").value); },
  angleRad() { return Number($("angle_deg").value) * Math.PI / 180; },
  wavelengthM() { return Number($("wavelength_nm").value) * 1e-9; },
  wminM() { return Number($("wmin_nm").value) * 1e-9; },
  wmaxM() { return Number($("wmax_nm").value) * 1e-9; },
  points() { return Math.round(Number($("points").value)); },
};

function cavityBase() {
  return {
    length_m: form.lengthM(),
    index: form.index(),
    reflectivity: form.reflectivity(),
    absorption: form.absorption(),
    angle_rad: form.angleRad(),
  };
}

function showError(msg) {
  $("err-text").textContent = msg;
  $("err-panel").hidden = false;
}

function hideError() {
  $("err-panel").hidden = true;
}

async function postJSON(path, payload) {
  const resp = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  const data = await resp.json();
  if (!resp.ok) {
    throw new Error(data.error || "后端返回状态 " + resp.status);
  }
  return data;
}

async function loadExample() {
  hideError();
  $("hint").textContent = "正在从 /api/example 读取 air-gap 算例…";
  try {
    const resp = await fetch("/api/example");
    const data = await resp.json();
    if (!resp.ok) throw new Error(data.error || "示例加载失败");
    $("length_mm").value = data.length_m * 1e3;
    $("index").value = data.index;
    $("reflectivity").value = data.reflectivity;
    $("absorption").value = data.absorption;
    $("angle_deg").value = data.angle_rad * 180 / Math.PI;
    $("wmin_nm").value = data.wavelength_min_m * 1e9;
    $("wmax_nm").value = data.wavelength_max_m * 1e9;
    $("points").value = data.points;
    $("wavelength_nm").value = ((data.wavelength_min_m + data.wavelength_max_m) / 2) * 1e9;
    $("hint").textContent = "已加载空气隙算例：L=1mm, n=1, R=0.9，波段 630–636 nm。点“计算光谱”看结果。";
  } catch (e) {
    showError(String(e));
  }
}

function fmtHz(v) {
  if (v >= 1e12) return (v / 1e12).toPrecision(4) + " THz";
  if (v >= 1e9) return (v / 1e9).toPrecision(4) + " GHz";
  if (v >= 1e6) return (v / 1e6).toPrecision(4) + " MHz";
  return v.toPrecision(4) + " Hz";
}

function fmtM(v) {
  const a = Math.abs(v);
  if (a >= 1e-3) return (v * 1e3).toPrecision(5) + " mm";
  if (a >= 1e-6) return (v * 1e6).toPrecision(5) + " µm";
  return (v * 1e9).toPrecision(5) + " nm";
}

async function runAiry() {
  hideError();
  $("hint").textContent = "POST /api/airy…";
  try {
    const d = await postJSON("/api/airy", Object.assign(cavityBase(), {
      wavelength_m: form.wavelengthM(),
    }));
    const rows = [
      ["波长", fmtM(d.wavelength_m)],
      ["透射率 T", d.transmission.toPrecision(6)],
      ["峰值透射 T_max", d.peak_transmission.toPrecision(6)],
      ["相位 δ", d.phase_delta_rad.toPrecision(6) + " rad"],
      ["失谐量", d.detuning_rad.toPrecision(6) + " rad"],
      ["近共振", d.near_resonance ? "是" : "否"],
      ["共振级次 m", String(d.resonance_order)],
      ["FSR", fmtHz(d.fsr_hz)],
      ["波长域 FSR @λ", fmtM(d.fsr_wavelength_m)],
      ["精细度 ℱ", d.finesse.toPrecision(5)],
    ];
    $("airy-table").innerHTML = rows
      .map((r) => "<tr><th>" + r[0] + "</th><td>" + r[1] + "</td></tr>")
      .join("");
    $("airy-panel").hidden = false;
    $("hint").textContent = "单点核算完成。";
  } catch (e) {
    showError(String(e));
    $("hint").textContent = "";
  }
}

function drawChart(d) {
  const svg = $("chart");
  const W = 760, H = 260, padL = 46, padB = 30, padT = 10, padR = 10;
  const wmin = d.wavelengths_m[0], wmax = d.wavelengths_m[d.wavelengths_m.length - 1];
  const x = (wl) => padL + (wl - wmin) / (wmax - wmin) * (W - padL - padR);
  const y = (t) => padT + (1 - t) * (H - padT - padB);
  let path = "";
  for (let i = 0; i < d.wavelengths_m.length; i++) {
    const px = x(d.wavelengths_m[i]).toFixed(2);
    const py = y(Math.max(0, Math.min(1, d.transmissions[i]))).toFixed(2);
    path += (i === 0 ? "M" : "L") + px + " " + py + " ";
  }
  let markers = "";
  for (const p of d.peaks) {
    const cx = x(p.wavelength_m).toFixed(2);
    const cy = y(p.transmission).toFixed(2);
    markers += '<circle cx="' + cx + '" cy="' + cy + '" r="3" fill="#c62828"/>';
  }
  const nTicks = 5;
  let ticks = "";
  for (let k = 0; k <= nTicks; k++) {
    const wl = wmin + (wmax - wmin) * k / nTicks;
    const px = x(wl).toFixed(2);
    ticks += '<line x1="' + px + '" y1="' + (H - padB) + '" x2="' + px + '" y2="' + (H - padB + 4) + '" stroke="#8896a6"/>';
    ticks += '<text x="' + px + '" y="' + (H - 8) + '" font-size="10" text-anchor="middle">' + (wl * 1e9).toFixed(1) + "</text>";
  }
  svg.innerHTML =
    '<rect x="0" y="0" width="' + W + '" height="' + H + '" fill="none"/>' +
    '<line x1="' + padL + '" y1="' + (H - padB) + '" x2="' + (W - padR) + '" y2="' + (H - padB) + '" stroke="#8896a6"/>' +
    '<text x="' + (padL - 8) + '" y="' + (H - padB + 14) + '" font-size="11" text-anchor="end">λ (nm)</text>' +
    '<text x="10" y="16" font-size="11">T</text>' +
    ticks +
    '<path d="' + path + '" fill="none" stroke="#1f6feb" stroke-width="1.2"/>' +
    markers;
}

async function runScan() {
  hideError();
  $("hint").textContent = "POST /api/scan…";
  try {
    const d = await postJSON("/api/scan", Object.assign(cavityBase(), {
      wavelength_min_m: form.wminM(),
      wavelength_max_m: form.wmaxM(),
      points: form.points(),
    }));
    $("fsr-hz").textContent = fmtHz(d.fsr_hz);
    $("fsr-wl").textContent = "波长域 " + fmtM(d.fsr_wavelength_m);
    $("finesse").textContent = d.finesse.toPrecision(5);
    $("eff-finesse").textContent = "等效(含吸收) " + d.effective_finesse.toPrecision(5);
    $("peak-count").textContent = String(d.peaks.length);
    $("expected-peaks").textContent = "预期 ~" + d.expected_peaks.toPrecision(3);
    if (d.spacing && d.spacing.count > 0) {
      $("spacing-dev").textContent = d.spacing.deviation_percent.toPrecision(3) + " %";
      $("spacing-ok").textContent = d.spacing.consistent_with_fsr ? "与 FSR 一致" : "偏离 FSR";
    } else {
      $("spacing-dev").textContent = "—";
      $("spacing-ok").textContent = "无峰可统计";
    }
    $("peak-table").innerHTML =
      "<tr><th>级次 m</th><th>波长</th><th>透射率</th><th>半高全宽</th></tr>" +
      d.peaks.map((p) =>
        "<tr><td>" + p.order + "</td><td>" + fmtM(p.wavelength_m) + "</td><td>" +
        p.transmission.toPrecision(5) + "</td><td>" + (p.fwhm_m >= 0 ? fmtM(p.fwhm_m) : "不可测") + "</td></tr>"
      ).join("");
    drawChart(d);
    $("scan-panel").hidden = false;
    $("hint").textContent = "光谱由 /api/scan 返回，共 " + d.wavelengths_m.length + " 点。";
  } catch (e) {
    showError(String(e));
    $("hint").textContent = "";
  }
}

async function runCross() {
  hideError();
  $("hint").textContent = "POST /api/cross…";
  try {
    const d = await postJSON("/api/cross", Object.assign(cavityBase(), {
      wavelength_min_m: form.wminM(),
      wavelength_max_m: form.wmaxM(),
      points: form.points(),
    }));
    $("cross-results").innerHTML = d.rules.map((r) =>
      '<div class="cross-rule ' + (r.pass ? "pass" : "fail") + '">' +
      '<div class="head">' + r.rule + " — " + (r.pass ? "PASS" : "FAIL") + "</div>" +
      "<p>" + r.summary + "</p>" +
      r.metrics.map((m) =>
        '<div class="muted">' + m.name + ": " + m.before.toPrecision(5) + " → " +
        m.after.toPrecision(5) + "（" + m.expect + "）</div>"
      ).join("") +
      "</div>"
    ).join("");
    $("cross-panel").hidden = false;
    $("hint").textContent = "交叉规则" + (d.all_pass ? "全部通过。" : "存在失败，见上。");
  } catch (e) {
    showError(String(e));
    $("hint").textContent = "";
  }
}

$("btn-example").addEventListener("click", loadExample);
$("btn-airy").addEventListener("click", runAiry);
$("btn-scan").addEventListener("click", runScan);
$("btn-cross").addEventListener("click", runCross);

// 初次打开自动加载示例并完成一次扫描，让用户立刻看到来自后端的谱线。
loadExample().then(runScan);
