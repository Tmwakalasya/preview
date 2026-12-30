// Decisions and resulting deployment states recorded from reconcile.go at ff0417c.
const outcomes = {
  "closed-failed-missing": ["none", "missing"],
  "closed-failed-older": ["delete", "missing"],
  "closed-failed-ready": ["delete", "missing"],
  "closed-failed-starting": ["delete", "missing"],
  "closed-passed-missing": ["none", "missing"],
  "closed-passed-older": ["delete", "missing"],
  "closed-passed-ready": ["delete", "missing"],
  "closed-passed-starting": ["delete", "missing"],
  "closed-stale-missing": ["none", "missing"],
  "closed-stale-older": ["delete", "missing"],
  "closed-stale-ready": ["delete", "missing"],
  "closed-stale-starting": ["delete", "missing"],
  "open-failed-missing": ["none", "missing"],
  "open-failed-older": ["none", "older"],
  "open-failed-ready": ["none", "ready"],
  "open-failed-starting": ["none", "starting"],
  "open-passed-missing": ["create", "starting"],
  "open-passed-older": ["update", "starting"],
  "open-passed-ready": ["none", "ready"],
  "open-passed-starting": ["wait", "starting"],
  "open-stale-missing": ["none", "missing"],
  "open-stale-older": ["none", "older"],
  "open-stale-ready": ["none", "ready"],
  "open-stale-starting": ["none", "starting"],
};
const byId = (id) => document.getElementById(id);
const groups = ["prstate", "build", "deployment"];
const val = (k) => document.querySelector('input[name="' + k + '"]:checked').value;
const set = (k, v) =>
  (document.querySelector('input[name="' + k + '"][value="' + v + '"]').checked = true);
const entries = {
  older: ["Ready", "abc123"],
  missing: ["No preview", "—"],
  starting: ["Starting", "def456"],
  ready: ["Ready", "def456"],
};
let count = 1;
function show() {
  const [pr, build, state] = groups.map(val);
  const [action, next] = outcomes[[pr, build, state].join("-")];
  const reason = {
    create: "The latest build passed. Create a deployment for def456 and wait for readiness.",
    update:
      "The build matches the PR. Replace abc123 with def456 and wait for the new revision to become ready.",
    wait: "The right revision is already starting. A repeated build leaves the rollout running.",
    delete: "The PR closed. Remove its preview, even if the deployment is still starting.",
    none:
      pr === "closed"
        ? "Cleanup is complete. A repeated closure leaves the preview absent."
        : build === "failed"
          ? "The build for def456 failed. Leave the deployment store unchanged."
          : build === "stale"
            ? "The build passed for abc123, but the PR now points to def456. Ignore the old result."
            : "The preview is ready at def456. No further changes are needed.",
  };
  for (const [prefix, key] of [
    ["prev", state],
    ["next", next],
  ]) {
    byId(prefix).textContent = entries[key][0];
    byId(prefix + "sha").textContent = entries[key][1];
  }
  byId("decision").textContent = action;
  byId("why").textContent = reason[action];
  byId("notice").textContent =
    count === 1
      ? ""
      : "Pass " +
        count +
        " · " +
        (state === next ? "The store stayed the same." : "The deployment changed.");
  return next;
}
document.querySelectorAll(".controls input").forEach((el) =>
  el.addEventListener("change", () => {
    count = 1;
    show();
  }),
);
byId("reset").onclick = () => {
  groups.forEach((g, i) => set(g, ["open", "passed", "older"][i]));
  count = 1;
  show();
};
byId("step").onclick = () => {
  const next = outcomes[groups.map(val).join("-")][1];
  set("deployment", next);
  count++;
  show();
};
show();
for (const btn of document.querySelectorAll(".copy")) {
  btn.onclick = async () => {
    const code = btn.previousElementSibling;
    try {
      await navigator.clipboard.writeText(code.textContent);
      btn.textContent = "Copied";
    } catch {
      const range = document.createRange();
      range.selectNodeContents(code);
      const sel = window.getSelection();
      sel.removeAllRanges();
      sel.addRange(range);
      btn.textContent = "Selected";
    }
    setTimeout(() => (btn.textContent = "Copy"), 2000);
  };
}
const links = [...document.querySelectorAll('nav a[href^="#"]')];
function current() {
  const active =
    links.filter((l) => document.querySelector(l.hash).getBoundingClientRect().top <= 120).pop() ||
    links[0];
  const link =
    window.scrollY + innerHeight >= document.documentElement.scrollHeight - 2
      ? links[links.length - 1]
      : active;
  for (const l of links) {
    if (l === link) l.setAttribute("aria-current", "location");
    else l.removeAttribute("aria-current");
  }
}
addEventListener("scroll", current, { passive: true });
addEventListener("resize", current);
current();
