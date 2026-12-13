// 画面の状態と描画。ファイルの読み書き・文字コード変換は Go 側（desktop/app.go）に任せる。

/** Go 側の App のメソッド。Wails が window.go に用意する。 */
const backend = window.go.main.App;

/** プレビューに描く行数の上限。これを超える分は省略する（保存内容には影響しない）。 */
const MAX_PREVIEW_LINES = 5000;
const TOAST_MS = 6000;
const LYRIC_PREFIX = "Lyric=";
const DEFAULT_SUFFIX = "_utf8";
const SUFFIX_STORAGE_KEY = "suffix";
/** ファイル名に使えない文字（ust8-core の `CheckSuffix` と同じ決まり）。 */
const FORBIDDEN_IN_FILE_NAME = /[/\\:*?"<>|\u0000-\u001f]/;
/** まだファイルがないときに、保存する名前の例として見せる名前。 */
const SAMPLE_FILE_NAME = "song.ust";

const state = {
  /** @type {Doc[]} */
  docs: [],
  /** 表示中のファイルのパス */
  activePath: null,
  tandokuon: false,
  changedOnly: false,
  /** 保存するファイル名の末尾につける文字 */
  suffix: loadSuffix(),
  /** ダイアログを開いている間は true。二重に開かないようにする。 */
  busy: false,
};

/**
 * @typedef {object} Doc Go の `Document` に、画面用の値を足したもの
 * @property {string} path
 * @property {string} name
 * @property {string} encoding
 * @property {boolean} lossy
 * @property {number} bytes
 * @property {number} notes
 * @property {string} text
 * @property {string} tandokuon
 * @property {number[]} changed
 * @property {boolean} saved
 */

const el = (id) => document.getElementById(id);
const ui = {
  fileList: el("file-list"),
  fileListEmpty: el("file-list-empty"),
  fileCount: el("file-count"),
  addFiles: el("add-files"),
  saveAll: el("save-all"),
  empty: el("empty"),
  pickFiles: el("pick-files"),
  workspace: el("workspace"),
  docName: el("doc-name"),
  docPath: el("doc-path"),
  saveDoc: el("save-doc"),
  lossyBanner: el("lossy-banner"),
  docEncoding: el("doc-encoding"),
  statNotes: el("stat-notes"),
  statChanged: el("stat-changed"),
  statSize: el("stat-size"),
  tandokuon: el("tandokuon"),
  changedOnly: el("changed-only"),
  previewMeta: el("preview-meta"),
  preview: el("preview"),
  suffix: el("suffix"),
  suffixField: el("suffix").parentElement,
  suffixExample: el("suffix-example"),
  suffixError: el("suffix-error"),
  toasts: el("toasts"),
};

const number = new Intl.NumberFormat("ja-JP");

const activeDoc = () => state.docs.find((doc) => doc.path === state.activePath) ?? null;

/** いまの設定で保存される本文。 */
const outputOf = (doc) => (state.tandokuon ? doc.tandokuon : doc.text);

/** 前回使った末尾の文字。保存できない環境では毎回既定値に戻る。 */
function loadSuffix() {
  try {
    return localStorage.getItem(SUFFIX_STORAGE_KEY) ?? DEFAULT_SUFFIX;
  } catch {
    return DEFAULT_SUFFIX;
  }
}

function storeSuffix(suffix) {
  try {
    localStorage.setItem(SUFFIX_STORAGE_KEY, suffix);
  } catch {
    // 覚えておけなくても、いまの画面では使える
  }
}

const suffixIsValid = () => !FORBIDDEN_IN_FILE_NAME.test(state.suffix);

/** 保存するときに提案する名前。拡張子の前に末尾の文字を足す（ust8-core の `OutputFileName` と同じ）。 */
function outputName(name) {
  const dot = name.lastIndexOf(".");
  return dot > 0 ? `${name.slice(0, dot)}${state.suffix}${name.slice(dot)}` : `${name}${state.suffix}`;
}

function formatBytes(bytes) {
  if (bytes < 1024) return `${number.format(bytes)} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

/** 本文を行に分ける。行末の CR と、最後の改行のあとの空行は表示しない。 */
function splitLines(text) {
  const lines = text.split("\n").map((line) => (line.endsWith("\r") ? line.slice(0, -1) : line));
  if (lines.at(-1) === "") lines.pop();
  return lines;
}

function icon(name) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("class", "fb-icon");
  const use = document.createElementNS("http://www.w3.org/2000/svg", "use");
  use.setAttribute("href", `#icon-${name}`);
  svg.append(use);
  return svg;
}

function node(tag, className, text) {
  const element = document.createElement(tag);
  if (className) element.className = className;
  if (text !== undefined) element.textContent = text;
  return element;
}

// ---------- 通知 ----------

const TOAST_ICONS = { positive: "check", notice: "alert", negative: "alert" };

/** @param {"positive" | "notice" | "negative"} color */
function toast(color, message) {
  const item = node("div", `fb-toast -color-${color}`);
  item.append(icon(TOAST_ICONS[color]), node("span", "", message));
  item.addEventListener("click", () => item.remove());
  ui.toasts.append(item);
  setTimeout(() => item.remove(), TOAST_MS);
}

/** ダイアログを伴う操作を、二重に走らせず、失敗を通知に変えて実行する。 */
async function run(task) {
  if (state.busy) return;
  state.busy = true;
  renderActions();
  try {
    await task();
  } catch (error) {
    toast("negative", String(error));
  } finally {
    state.busy = false;
    render();
  }
}

// ---------- 操作 ----------

async function loadPaths(paths) {
  if (paths.length === 0) return;
  const results = await Promise.allSettled(paths.map((path) => backend.ReadDocument(path)));
  let firstLoaded = null;
  for (const result of results) {
    if (result.status === "rejected") {
      toast("negative", String(result.reason));
      continue;
    }
    const doc = { ...result.value, saved: false };
    const index = state.docs.findIndex((other) => other.path === doc.path);
    if (index === -1) state.docs.push(doc);
    else state.docs[index] = doc;
    firstLoaded ??= doc.path;
  }
  if (firstLoaded) state.activePath = firstLoaded;
  render();
}

const pickFiles = () => run(async () => loadPaths(await backend.PickFiles()));

const saveActive = () =>
  run(async () => {
    const doc = activeDoc();
    if (!doc) return;
    const item = { sourcePath: doc.path, text: outputOf(doc) };
    const savedPath = await backend.SaveDocument(item, state.suffix);
    if (!savedPath) return;
    doc.saved = true;
    toast("positive", `保存しました: ${savedPath}`);
  });

const saveAll = () =>
  run(async () => {
    if (state.docs.length === 0) return;
    const items = state.docs.map((doc) => ({ sourcePath: doc.path, text: outputOf(doc) }));
    const report = await backend.SaveAll(items, state.suffix);
    if (!report) return;
    for (const doc of state.docs) {
      if (report.saved.includes(doc.path)) doc.saved = true;
    }
    if (report.saved.length > 0) {
      toast("positive", `${report.saved.length} 件を保存しました`);
    }
    if (report.skipped.length > 0) {
      toast("notice", `同じ名前のファイルがあるため保存しませんでした: ${report.skipped.join("、")}`);
    }
    if (report.failed.length > 0) {
      toast("negative", `保存できませんでした: ${report.failed.join("、")}`);
    }
  });

/** ファイルを一覧から外す。元のファイルにも保存したファイルにも触れない。 */
function closeDoc(path) {
  const index = state.docs.findIndex((doc) => doc.path === path);
  if (index === -1) return;
  state.docs.splice(index, 1);
  if (state.activePath === path) {
    state.activePath = (state.docs[index] ?? state.docs[index - 1])?.path ?? null;
  }
  render();
}

function selectDoc(path) {
  state.activePath = path;
  render();
}

// ---------- 描画 ----------

function render() {
  const doc = activeDoc();
  renderFileList();
  renderActions();
  renderSuffix();
  ui.tandokuon.checked = state.tandokuon;
  ui.empty.hidden = doc !== null;
  ui.workspace.hidden = doc === null;
  if (doc) renderDoc(doc);
  else ui.docEncoding.textContent = "Shift_JIS → UTF-8";
}

function renderActions() {
  const disabled = state.busy;
  const cannotSave = disabled || !suffixIsValid();
  ui.addFiles.disabled = disabled;
  ui.pickFiles.disabled = disabled;
  ui.saveDoc.disabled = cannotSave;
  ui.saveAll.disabled = cannotSave || state.docs.length === 0;
}

function renderSuffix() {
  const valid = suffixIsValid();
  if (ui.suffix.value !== state.suffix) ui.suffix.value = state.suffix;
  ui.suffixField.classList.toggle("-invalid", !valid);
  ui.suffix.setAttribute("aria-invalid", String(!valid));
  ui.suffixError.hidden = valid;
  ui.suffixExample.textContent = outputName(activeDoc()?.name ?? SAMPLE_FILE_NAME);
}

function renderFileList() {
  ui.fileCount.textContent = number.format(state.docs.length);
  ui.fileListEmpty.hidden = state.docs.length > 0;
  ui.fileList.replaceChildren(
    ...state.docs.map((doc) => {
      const current = doc.path === state.activePath;
      const select = node("button", "_select");
      select.type = "button";
      select.title = doc.path;
      if (current) select.setAttribute("aria-current", "true");
      select.append(icon("file"), node("span", "_name", doc.name));
      if (doc.saved) {
        const saved = node("span", "_saved");
        saved.title = "保存済み";
        saved.setAttribute("aria-label", "保存済み");
        saved.append(icon("check"));
        select.append(saved);
      }
      select.addEventListener("click", () => selectDoc(doc.path));

      const close = node("button", "_close");
      close.type = "button";
      close.title = "一覧から外す";
      close.setAttribute("aria-label", `${doc.name} を一覧から外す`);
      close.append(icon("close"));
      close.addEventListener("click", () => closeDoc(doc.path));

      const item = node("li", current ? "app-file -current" : "app-file");
      item.append(select, close);
      return item;
    }),
  );
}

function renderDoc(doc) {
  ui.docName.textContent = doc.name;
  ui.docPath.textContent = doc.path;
  ui.docPath.title = doc.path;
  ui.lossyBanner.hidden = !doc.lossy;

  ui.docEncoding.textContent = doc.encoding === "UTF-8" ? "UTF-8（変換不要）" : `${doc.encoding} → UTF-8`;
  ui.statNotes.textContent = number.format(doc.notes);
  ui.statChanged.textContent = number.format(doc.changed.length);
  ui.statSize.textContent = formatBytes(doc.bytes);

  const canFilter = state.tandokuon && doc.changed.length > 0;
  ui.changedOnly.disabled = !canFilter;
  ui.changedOnly.checked = canFilter && state.changedOnly;

  renderPreview(doc, canFilter && state.changedOnly);
}

function renderPreview(doc, changedOnly) {
  const before = splitLines(doc.text);
  const after = state.tandokuon ? splitLines(doc.tandokuon) : before;
  const changed = new Set(state.tandokuon ? doc.changed : []);
  const indexes = changedOnly ? doc.changed : [...before.keys()];
  const shown = indexes.slice(0, MAX_PREVIEW_LINES);

  const lines = shown.map((index) => {
    const line = node("div", "_line");
    const code = node("span", "_code");
    if (changed.has(index)) {
      line.classList.add("-changed");
      code.append(
        LYRIC_PREFIX,
        node("del", "", before[index].slice(LYRIC_PREFIX.length)),
        node("ins", "", after[index].slice(LYRIC_PREFIX.length)),
      );
    } else {
      code.textContent = after[index];
    }
    line.append(node("span", "_no", String(index + 1)), code);
    return line;
  });
  if (indexes.length > shown.length) {
    const rest = number.format(indexes.length - shown.length);
    lines.push(node("p", "_note", `残り ${rest} 行は省略しています（保存には含まれます）`));
  }

  const scrollTop = ui.preview.dataset.path === doc.path ? ui.preview.scrollTop : 0;
  ui.preview.replaceChildren(...lines);
  ui.preview.dataset.path = doc.path;
  ui.preview.scrollTop = scrollTop;

  const total = `全 ${number.format(before.length)} 行`;
  ui.previewMeta.textContent = state.tandokuon
    ? `${total}・${number.format(doc.changed.length)} 行が変わります`
    : total;
}

// ---------- イベント ----------

ui.addFiles.addEventListener("click", pickFiles);
ui.pickFiles.addEventListener("click", pickFiles);
ui.saveDoc.addEventListener("click", saveActive);
ui.saveAll.addEventListener("click", saveAll);

ui.tandokuon.addEventListener("change", () => {
  state.tandokuon = ui.tandokuon.checked;
  // 保存される内容が変わるので、保存済みの印を外す
  for (const doc of state.docs) doc.saved = false;
  render();
});

ui.changedOnly.addEventListener("change", () => {
  state.changedOnly = ui.changedOnly.checked;
  ui.preview.dataset.path = "";
  render();
});

ui.suffix.addEventListener("input", () => {
  state.suffix = ui.suffix.value;
  storeSuffix(state.suffix);
  // 1 文字ごとにプレビューまで描き直さないよう、関係するところだけ更新する
  renderSuffix();
  renderActions();
});

// ブラウザ標準の右クリックメニュー（再読み込みなど）は出さない
window.addEventListener("contextmenu", (event) => event.preventDefault());

// ドラッグ中の表示は CSS（body:has(.wails-drop-target-active)）で切り替える
window.runtime.OnFileDrop((_x, _y, paths) => {
  loadPaths(paths).catch((error) => toast("negative", String(error)));
}, true);

render();
