// Browser side of the rendered output. Defines window.WIKITM.
//
// Load it in <head> as a plain <script>, not async. If a reader clicks a
// footnote before this loads, it errors.
(function () {
  "use strict";
  if (window.WIKITM && window.WIKITM.loaded) return;
  var W = (window.WIKITM = window.WIKITM || {});
  W.loaded = true;
  W.page = W.page || {};
  var utils = (W.page.utils = W.page.utils || {});
  var listeners = (W.page.listeners = W.page.listeners || {});

  // host can override any of these, before or after loading, we don't clobber
  function define(obj, name, fn) {
    if (typeof obj[name] !== "function") obj[name] = fn;
  }

  // Closest element with that id. Two forum posts on one page can both have
  // a footnote-1, each ref should jump to its own.
  function near(id, from) {
    var sel = '[id="' + String(id).replace(/["\\]/g, "\\$&") + '"]';
    for (var el = from && from.parentNode; el; el = el.parentNode) {
      if (el.querySelector) {
        var found = el.querySelector(sel);
        if (found) return found;
      }
    }
    return document.getElementById(id);
  }

  function clicked(e) {
    e = e || window.event;
    return e && e.target && e.target.closest ? e.target.closest("a") || e.target : null;
  }

  // footnotes, bibliography, equations
  define(utils, "scrollToReference", function (id) {
    var el = near(id, clicked());
    if (el) el.scrollIntoView({ behavior: "smooth", block: "center" });
  });

  // [[toc]] fold / unfold links
  function toc(e, fold) {
    var a = clicked(e);
    var box = a && a.closest("#toc");
    if (!box) return;
    if (e && e.preventDefault) e.preventDefault();
    var list = box.querySelector("#toc-list");
    var links = box.querySelectorAll("#toc-action-bar > a");
    if (list) list.style.display = fold ? "none" : "";
    if (links[0]) links[0].style.display = fold ? "none" : "";
    if (links[1]) links[1].style.display = fold ? "" : "none";
  }
  define(listeners, "foldToc", function (e) { toc(e, true); });
  define(listeners, "unfoldToc", function (e) { toc(e, false); });

  // [[button]]. What these actually do is the host's job. Either replace
  // the functions or listen for "wikitm:button" (detail is {type, tags}).
  // print works without a host.
  function button(e, tags) {
    var a = clicked(e);
    if (!a) return;
    if (e && e.preventDefault) e.preventDefault();
    var type = a.getAttribute("data-button-type") || "";
    a.dispatchEvent(new CustomEvent("wikitm:button", {
      bubbles: true,
      detail: { type: type, tags: tags === undefined ? null : String(tags) },
    }));
  }
  ["editClick", "append", "toggleEditSections", "historyClick", "filesClick", "editTags",
    "viewSourceClick", "backlinksClick", "deletePage", "renamePage", "siteTools",
    "editMetaClick", "watchersClick", "parentClick", "blockClick", "updateTagsByButton"].forEach(function (name) {
    define(listeners, name, button);
  });
  define(listeners, "printClick", function (e) {
    if (e && e.preventDefault) e.preventDefault();
    window.print();
  });
  // /talk:<page>, same as Wikidot
  define(listeners, "talkClick", function (e) {
    if (e && e.preventDefault) e.preventDefault();
    window.location.href = "/talk:" + window.location.pathname.replace(/^\/+/, "").split("/")[0];
  });

  // Collapsibles and tabs have no onclick, we find them by data-wikitm.
  // Set WIKITM.handlesBlocks = true before loading to do it yourself.
  if (!W.handlesBlocks) {
    document.addEventListener("click", function (e) {
      var a = e.target.closest && e.target.closest('a[data-wikitm]');
      if (!a) return;
      var hook = a.getAttribute("data-wikitm");
      if (hook === "collapsible-unfold" || hook === "collapsible-fold") {
        var block = a.closest(".collapsible-block");
        var folded = block && block.querySelector(":scope > .collapsible-block-folded");
        var unfolded = block && block.querySelector(":scope > .collapsible-block-unfolded");
        if (!folded || !unfolded) return;
        e.preventDefault();
        var open = hook === "collapsible-unfold";
        unfolded.style.display = open ? "" : "none";
        folded.style.display = open ? "none" : "";
      } else if (hook === "tab") {
        var li = a.closest(".yui-nav > li");
        var view = li && li.closest(".yui-navset");
        var content = view && view.querySelector(":scope > .yui-content");
        if (!content) return;
        e.preventDefault();
        var tabs = li.parentNode.children;
        for (var i = 0; i < tabs.length; i++) {
          var on = tabs[i] === li;
          tabs[i].classList.toggle("selected", on);
          if (content.children[i]) content.children[i].style.display = on ? "" : "none";
        }
      }
    });
  }

  // Foldable lists in [[div class="foldable-list-container"]], copies what
  // Wikidot's page script does. Items with a sublist start folded, their
  // first text turns into a toggle link. Items leading to a link to the
  // current page start open. Some sites build whole components on this.
  //
  // Content inserted later (live preview etc.) needs
  // WIKITM.page.fixers.foldableLists(el) called on it.
  var fixers = (W.page.fixers = W.page.fixers || {});
  function foldToggle(e) {
    var t = e.target;
    // real links just navigate, only javascript:; toggles
    if (t.tagName === "A" && t.href !== "javascript:;") return;
    // the box can be inside the item too, so look outside it as well
    var li = t.closest && t.closest("li");
    if (!li) return;
    var list = li.getElementsByTagName("ul")[0];
    if (li.classList.contains("folded")) {
      li.classList.replace("folded", "unfolded");
      if (list) list.style.display = list.wikitmDisplay || "";
    } else if (li.classList.contains("unfolded")) {
      li.classList.replace("unfolded", "folded");
      if (list) list.style.display = "none";
    }
  }
  define(fixers, "foldableLists", function (root) {
    if (W.handlesBlocks) return;
    var boxes = (root || document).querySelectorAll("div.foldable-list-container");
    for (var i = 0; i < boxes.length; i++) {
      var box = boxes[i];
      if (box.wikitmFolds) continue;
      box.wikitmFolds = true;
      var lists = box.getElementsByTagName("ul");
      for (var j = 0; j < lists.length; j++) {
        var li = lists[j].parentNode.closest("li");
        if (!li || !box.contains(li)) continue;
        lists[j].wikitmDisplay = lists[j].style.display;
        lists[j].style.display = "none";
        li.classList.add("folded");
        var first = li.firstChild;
        if (first && first.tagName !== "A") {
          var a = document.createElement("a");
          a.href = "javascript:;";
          li.insertBefore(a, first);
          a.appendChild(first);
        }
      }
      var links = box.getElementsByTagName("a");
      for (var k = 0; k < links.length; k++) {
        if (links[k].href.replace(/^[a-z]*:\/\/[^\/]+\/([^\/]+).*/, "/$1") !== window.location.pathname) continue;
        for (var el = links[k].parentNode; el && el !== box; el = el.parentNode) {
          if (el.tagName === "LI" && el.classList.contains("folded")) {
            el.classList.replace("folded", "unfolded");
            var ul = el.getElementsByTagName("ul")[0];
            ul.style.display = ul.wikitmDisplay || "";
          }
        }
      }
      box.addEventListener("click", foldToggle);
    }
  });
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", function () { fixers.foldableLists(); });
  } else {
    fixers.foldableLists();
  }

  // Height messages from [[html]] frames (FrameScript). Match by source
  // window, not id. Two forum posts can have frames with the same id.
  window.addEventListener("message", function (e) {
    var d = e.data;
    if (!d || typeof d.wikitmFrame !== "string" || typeof d.height !== "number" || !(d.height >= 0)) return;
    var frames = document.querySelectorAll("iframe.html-block-iframe");
    for (var i = 0; i < frames.length; i++) {
      if (frames[i].contentWindow === e.source) {
        frames[i].style.height = Math.ceil(d.height) + "px";
        return;
      }
    }
  });
})();
