/* Playing Mozart with Claude: the home page's two small animations.

   1. The title appears letter by letter in the rhythm of the opening notes:
      its 26 characters are spread over the 32 moments at which notes sound.
   2. The stave of the score excerpt starts empty. Beside its label is a round play
      button. Pressing the button plays a short clip of those bars, and each note appears
      at the moment it sounds (the times come from site/opening.js), and the
      title appears again with them. Pressing it again starts over.

   Without this script the title and the whole excerpt are simply there. When the
   visitor has asked their device for less motion, the notes are there from the
   start and the button only plays the clip. */
(function () {
  "use strict";

  var still = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  var NOTE_STEP = 95;                             // milliseconds between notes, when there are no times to follow
  var VOLUME = 0.6;                               // the clip plays softly
  var opening = window.OPENING;                   // { src, times } from site/opening.js, if present

  // ---- the title: one <span> per letter -----------------------------------

  var title = document.querySelector(".type-in"), letters = [];
  if (title && !still) {
    var text = title.textContent;
    title.setAttribute("aria-label", text);       // screen readers get the whole title at once
    title.textContent = "";
    letters = text.split("").map(function (character) {
      var span = document.createElement("span");
      span.className = "letter";
      span.setAttribute("aria-hidden", "true");
      span.textContent = character;
      title.appendChild(span);
      return span;
    });
  }

  // ---- the excerpt: work out the order in which its parts appear ----------

  var figure = document.querySelector(".excerpt");
  var svg = figure && figure.querySelector(".stave svg");
  var button = figure && figure.querySelector(".excerpt-play");
  var steps = [];                                 // each step: the elements that appear together
  var parts = [];

  if (svg) {
    var systems = Array.prototype.slice.call(svg.querySelectorAll(".system"));
    parts = Array.prototype.slice.call(
      svg.querySelectorAll(".note, .rest, .slur, .tie, .beam > polygon, .chord > .stem, .ledgerLines > path"));
    parts = parts.map(function (el) {
      var head = el.matches(".note") && el.querySelector(".notehead");   // a note's place is its head, not its sharp
      return { el: el, line: systems.indexOf(el.closest(".system")), x: (head || el).getBoundingClientRect().left,
               sounds: el.matches(".note") };              // a note starts a new step; rests, beams and slurs join one
    }).sort(function (a, b) { return a.line - b.line || a.x - b.x || (b.sounds - a.sounds); });

    var line = -1, x = -1e9, stepPlace = [];      // stepPlace: where each step is (line and x)
    var together = svg.getBoundingClientRect().width / 250;   // heads this close are played together
    parts.forEach(function (part) {
      // A note further right (or on the next line) starts a new step; notes of both hands
      // at the same place, and the beams and slurs that begin there, join the step.
      if (part.line !== line || (part.sounds && part.x > x + together)) {
        steps.push([]); line = part.line; x = part.x;
        stepPlace.push({ line: line, x: x });
      }
      steps[steps.length - 1].push(part.el);
    });
  }

  // The moment (seconds from the start) at which each step appears.
  var times = opening && opening.times.length === steps.length
    ? opening.times
    : steps.map(function (_, i) { return i * NOTE_STEP / 1000; });
  if (!times.length) times = letters.map(function (_, n) { return n * NOTE_STEP / 1000; });   // no excerpt on the page
  var stepLength = times.length > 1 ? 1000 * (times[times.length - 1] - times[0]) / (times.length - 1) : NOTE_STEP;

  // Which letters of the title appear at each of those moments: the letters are
  // spread evenly over them, in order.
  var letterSteps = times.map(function () { return []; });
  letters.forEach(function (span, n) {
    letterSteps[Math.min(times.length - 1, Math.floor(n * times.length / letters.length))].push(span);
  });
  function hideLetters() {
    letters.forEach(function (span) { span.style.transition = "none"; span.classList.remove("on"); });
    if (title) title.getBoundingClientRect();
    letters.forEach(function (span) { span.style.transition = ""; });
  }

  // A slur is not switched on at once: it is uncovered from left to right
  // for as long as the notes under it take to appear.
  parts.forEach(function (part) {
    if (!part.el.matches(".slur, .tie")) return;
    var right = part.el.getBoundingClientRect().right;
    var under = stepPlace.filter(function (s) { return s.line === part.line && s.x >= part.x - 3 && s.x <= right; }).length;
    part.slurTime = "clip-path " + Math.max(1, under) * stepLength + "ms linear";
  });

  function hideNotes() {                          // at once, without the slurs sliding back
    parts.forEach(function (part) { part.el.style.transition = "none"; part.el.classList.add("waiting"); });
    if (svg) svg.getBoundingClientRect();         // let the browser take that in before transitions return
    parts.forEach(function (part) { part.el.style.transition = part.slurTime || ""; });
  }

  // ---- the play button: the clip, and the notes in time with it -----------

  var clip = opening ? new Audio(opening.src) : null;
  if (clip) { clip.preload = "none"; clip.volume = VOLUME; }
  var run = 0;                                    // goes up each time the button is pressed

  // Show the title's letters, and the notes too if asked, each at its moment.
  // `seconds` tells the time: the clip's clock while it plays, else the page's.
  function appear(withNotes, seconds) {
    var mine = ++run, i = 0;
    (function frame() {
      if (mine !== run) return;                   // started again meanwhile
      var t = seconds();
      while (i < times.length && times[i] <= t) {
        letterSteps[i].forEach(function (span) { span.classList.add("on"); });
        if (withNotes && steps[i]) steps[i].forEach(function (el) { el.classList.remove("waiting"); });
        i++;
      }
      if (i < times.length) requestAnimationFrame(frame);
    })();
  }
  function pageClock() {
    var began = performance.now();
    return function () { return (performance.now() - began) / 1000; };
  }

  function start() {                              // the play button: title and notes together, with the clip
    if (still) { if (clip) { clip.currentTime = 0; clip.play().catch(function () {}); } return; }
    run++;                                        // stop whatever was appearing
    hideNotes(); hideLetters();
    if (!clip) { appear(true, pageClock()); return; }
    clip.pause();
    clip.currentTime = 0;
    clip.play().then(
      function () { appear(true, function () { return clip.currentTime; }); },
      function () { appear(true, pageClock()); });            // no sound available: the same rhythm, silently
  }

  if (button && svg) {
    button.hidden = false;
    button.addEventListener("click", start);
    if (!still) hideNotes();                      // the stave starts empty
    // Starting one of the recordings on the page stops the clip.
    document.addEventListener("click", function (event) {
      if (clip && event.target.closest(".piece")) clip.pause();
    });
  }

  // When the page opens the title appears on its own, silently, in that rhythm.
  if (letters.length) appear(false, pageClock());
})();
