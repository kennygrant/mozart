/* Playing Mozart with Claude: the player on the home page.

   One <audio> element plays whichever piece was chosen. Each row draws its own
   little waveform from site/waveforms.js and fills it in as the piece plays.
   When a piece ends, the next one starts, to the end of the list.
   Space pauses and resumes; the left and right arrow keys jump five seconds.
   Used by the variations page (13 rows) and the home page (one row). */
(function () {
  "use strict";

  var WIDTH = 1100, HEIGHT = 100;            // the waveform's drawing space (it stretches to fit)
  var SVG = "http://www.w3.org/2000/svg";
  var rows = Array.prototype.slice.call(document.querySelectorAll(".piece"));
  var playAll = document.querySelector(".play-all");
  var playAllLabel = playAll && playAll.querySelector(".label");   // the home page has no "Play all"
  var status = document.querySelector(".status");
  var audio = new Audio();
  audio.preload = "none";
  var current = -1;                          // index of the row that is loaded, -1 = none yet

  // ---- drawing -----------------------------------------------------------

  function clock(seconds) {
    var s = Math.round(seconds);
    return Math.floor(s / 60) + ":" + String(s % 60).padStart(2, "0");
  }

  // One path holding every bar: bar i is 7 wide, centred on the middle line.
  function barsPath(bars) {
    var step = WIDTH / bars.length, d = "";
    for (var i = 0; i < bars.length; i++) {
      var h = Math.max(3, bars[i]);          // even silence leaves a trace
      d += "M" + (i * step + 1.5).toFixed(1) + " " + ((HEIGHT - h) / 2).toFixed(1) + "h7v" + h + "h-7z";
    }
    return d;
  }

  function el(name, attrs) {
    var node = document.createElementNS(SVG, name);
    for (var key in attrs) node.setAttribute(key, attrs[key]);
    return node;
  }

  rows.forEach(function (row, i) {
    var data = (window.WAVEFORMS || {})[row.dataset.piece];
    row.seconds = data ? data.seconds : 0;
    row.querySelector(".time").textContent = clock(row.seconds);
    if (!data) return;

    // The same bars twice: once in the quiet colour, once in the played colour,
    // the second shown only as far as the music has got (the clip's width).
    var svg = row.querySelector(".wave"), d = barsPath(data.bars);
    var clip = el("clipPath", { id: "played-" + i });
    row.clip = el("rect", { x: 0, y: 0, width: 0, height: HEIGHT });
    clip.appendChild(row.clip);
    svg.appendChild(clip);
    svg.appendChild(el("path", { "class": "rest", d: d }));
    svg.appendChild(el("path", { "class": "done", d: d, "clip-path": "url(#played-" + i + ")" }));
  });

  function length(row) {                     // the true length once the file is loaded
    return row === rows[current] && isFinite(audio.duration) && audio.duration > 0 ? audio.duration : row.seconds;
  }

  function paint() {
    rows.forEach(function (row, i) {
      var on = i === current, playing = on && !audio.paused;
      row.classList.toggle("current", on);
      row.classList.toggle("playing", playing);
      var name = row.querySelector(".title").textContent;
      row.querySelector("button").setAttribute("aria-label", (playing ? "Pause " : "Play ") + name);
      if (row.clip) row.clip.setAttribute("width", on && length(row) ? WIDTH * audio.currentTime / length(row) : 0);
    });
    if (!playAll) return;
    var playing = current >= 0 && !audio.paused;
    playAll.classList.toggle("playing", playing);
    playAllLabel.textContent = playing ? "Pause" : current >= 0 ? "Continue" : playAll.dataset.label;
  }

  function tick() {                          // keep the fill moving smoothly while playing
    paint();
    if (!audio.paused) requestAnimationFrame(tick);
  }

  // ---- playing -----------------------------------------------------------

  function load(i) {
    current = i;
    audio.src = rows[i].dataset.src;
    if (status) status.textContent = "";
    if ("mediaSession" in navigator && window.MediaMetadata) {
      navigator.mediaSession.metadata = new MediaMetadata({
        title: rows[i].querySelector(".title").textContent,
        artist: document.body.dataset.work || "Mozart",
        album: "Playing Mozart with Claude"
      });
    }
  }

  function play(i) {
    if (i !== current) load(i);
    audio.play().catch(function () { /* the "error" handler below reports it */ });
  }

  function toggle(i) {
    if (i === current && !audio.paused) audio.pause(); else play(i);
  }

  rows.forEach(function (row, i) {
    row.querySelector("button").addEventListener("click", function () { toggle(i); });

    // Click the waveform to start from that moment.
    row.querySelector(".wave").addEventListener("click", function (event) {
      var box = this.getBoundingClientRect();
      var share = Math.min(1, Math.max(0, (event.clientX - box.left) / box.width));
      if (i !== current) load(i);
      var seek = function () { audio.currentTime = share * length(row); };
      if (audio.readyState >= 1) seek(); else audio.addEventListener("loadedmetadata", seek, { once: true });
      play(i);
    });
  });

  if (playAll) playAll.addEventListener("click", function () { toggle(current < 0 ? 0 : current); });

  // The keyboard: space pauses and resumes, the left and right arrows jump five seconds.
  // (When a button or link has the focus, space keeps its usual meaning: press that button.)
  document.addEventListener("keydown", function (event) {
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    var onControl = event.target.closest && event.target.closest("button, a, input, textarea, select");
    if (event.key === " " && !onControl) {
      event.preventDefault();
      toggle(current < 0 ? 0 : current);
    } else if ((event.key === "ArrowLeft" || event.key === "ArrowRight") && current >= 0 && !onControl) {
      event.preventDefault();
      var to = audio.currentTime + (event.key === "ArrowRight" ? 5 : -5);
      audio.currentTime = Math.min(Math.max(0, to), Math.max(0, length(rows[current]) - 0.25));
    }
  });

  audio.addEventListener("play", tick);
  audio.addEventListener("pause", paint);
  audio.addEventListener("seeked", paint);
  audio.addEventListener("ended", function () {
    var alone = rows[current].closest(".example");        // an example on the home page plays once and stops
    var next = rows[current + 1];                         // a list plays to its own end, not on into the next list
    if (!alone && next && next.parentNode === rows[current].parentNode) play(current + 1);
    else { current = -1; paint(); }                       // the set is over: back to the start
  });
  audio.addEventListener("error", function () {
    if (status) status.textContent = "This piece could not be loaded. Please try again.";
    paint();
  });

  paint();
})();
