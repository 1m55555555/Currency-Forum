const API_BASE = "";
let token = localStorage.getItem("forum_token") || "";
let articlePage = 1;
let ratePage = 1;

const el = (id) => document.getElementById(id);
const dom = {
  authState: el("auth-state"),
  articleCount: el("article-count"),
  rateCount: el("rate-count"),
  log: el("log-box"),
  detailBox: el("detail-box"),
  articleList: el("article-list"),
  rateList: el("rate-list"),
  toast: el("toast"),
  articlePageLabel: el("article-page-label"),
  ratePageLabel: el("rate-page-label"),
};

function normalizeToken(rawToken) {
  if (!rawToken) return "";
  if (rawToken.startsWith("Bearer ")) return rawToken;
  return `Bearer ${rawToken.replace(/^Bearer/i, "").trim()}`;
}

function setToken(nextToken) {
  token = normalizeToken(nextToken);
  if (token) {
    localStorage.setItem("forum_token", token);
    dom.authState.textContent = "已登录";
  } else {
    localStorage.removeItem("forum_token");
    dom.authState.textContent = "未登录";
  }
}

function showToast(type, text) {
  dom.toast.className = `toast show ${type}`;
  dom.toast.textContent = text;
  setTimeout(() => {
    dom.toast.className = "toast";
  }, 1800);
}

function appendLog(title, payload) {
  const now = new Date().toLocaleTimeString();
  const text = `[${now}] ${title}\n${JSON.stringify(payload, null, 2)}\n\n`;
  dom.log.textContent = text + dom.log.textContent;
}

function setPending(button, pending) {
  if (!button) return;
  button.disabled = pending;
  button.style.opacity = pending ? "0.72" : "1";
}

async function request(path, options = {}) {
  const headers = {
    "Content-Type": "application/json",
    ...(options.headers || {}),
  };
  if (token) headers.Authorization = token;

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  const text = await res.text();
  let data = {};
  try {
    data = text ? JSON.parse(text) : {};
  } catch {
    data = { raw: text };
  }

  if (!res.ok) {
    throw new Error(data.error || data.raw || `HTTP ${res.status}`);
  }
  return data;
}

function formatDate(value) {
  if (!value) return "-";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleString();
}

function getArticlePayload() {
  return {
    title: el("article-title").value.trim(),
    preview: el("article-preview").value.trim(),
    content: el("article-content").value.trim(),
    baseCurrency: el("article-base-currency").value.trim().toUpperCase(),
    quoteCurrency: el("article-quote-currency").value.trim().toUpperCase(),
  };
}

function getCredentials() {
  return {
    username: el("username").value.trim(),
    password: el("password").value.trim(),
  };
}

function renderArticles(result) {
  const items = result.items || [];
  const pagination = result.pagination || { page: 1, total: items.length };

  dom.articleList.innerHTML = "";
  dom.articleCount.textContent = String(pagination.total || items.length);
  dom.articlePageLabel.textContent = `第 ${pagination.page} 页`;

  if (!items.length) {
    const li = document.createElement("li");
    li.textContent = "暂无文章，可以先发布一篇试试。";
    dom.articleList.appendChild(li);
    return;
  }

  items.forEach((item) => {
    const li = document.createElement("li");
    const pair = `${item.baseCurrency}/${item.quoteCurrency}`;
    const author = item.author?.username || `用户#${item.authorId}`;
    const created = formatDate(item.CreatedAt || item.createdAt);
    li.innerHTML = `
      <strong>#${item.ID || item.id} ${item.title}</strong><br>
      ${item.preview}<br>
      <small>作者：${author} | 币种对：${pair} | 点赞：${item.likesCount}</small><br>
      <small>创建时间：${created}</small>
    `;
    dom.articleList.appendChild(li);
  });
}

function renderRates(result) {
  const items = result.items || [];
  const pagination = result.pagination || { page: 1, total: items.length };

  dom.rateList.innerHTML = "";
  dom.rateCount.textContent = String(pagination.total || items.length);
  dom.ratePageLabel.textContent = `第 ${pagination.page} 页`;

  if (!items.length) {
    const li = document.createElement("li");
    li.textContent = "暂无汇率记录。";
    dom.rateList.appendChild(li);
    return;
  }

  items.forEach((item) => {
    const li = document.createElement("li");
    li.textContent = `${item.baseCurrency} -> ${item.quoteCurrency} = ${item.rate} | 来源: ${item.source} | 时间: ${formatDate(item.capturedAt || item.CapturedAt)}`;
    dom.rateList.appendChild(li);
  });
}

function articleQuery() {
  const params = new URLSearchParams({
    page: String(articlePage),
    size: el("article-size").value || "10",
    keyword: el("article-keyword").value.trim(),
    author: el("article-author").value.trim(),
    baseCurrency: el("article-filter-base").value.trim().toUpperCase(),
    quoteCurrency: el("article-filter-quote").value.trim().toUpperCase(),
    sort: el("article-sort").value,
  });
  return `/api/articles?${params.toString()}`;
}

function rateQuery() {
  const params = new URLSearchParams({
    page: String(ratePage),
    size: "10",
    baseCurrency: el("rate-filter-base").value.trim().toUpperCase(),
    quoteCurrency: el("rate-filter-quote").value.trim().toUpperCase(),
    source: el("rate-filter-source").value.trim(),
    latestOnly: String(el("rate-latest-only").checked),
  });
  return `/api/exchangeRates?${params.toString()}`;
}

function bindAuth() {
  const registerBtn = el("btn-register");
  const loginBtn = el("btn-login");

  registerBtn.onclick = async () => {
    setPending(registerBtn, true);
    try {
      const data = await request("/api/auth/register", {
        method: "POST",
        body: JSON.stringify(getCredentials()),
      });
      if (data.token) setToken(data.token);
      appendLog("注册成功", data);
      showToast("ok", "注册成功");
    } catch (err) {
      appendLog("注册失败", { error: err.message });
      showToast("bad", `注册失败: ${err.message}`);
    } finally {
      setPending(registerBtn, false);
    }
  };

  loginBtn.onclick = async () => {
    setPending(loginBtn, true);
    try {
      const data = await request("/api/auth/login", {
        method: "POST",
        body: JSON.stringify(getCredentials()),
      });
      if (data.token) setToken(data.token);
      appendLog("登录成功", data);
      showToast("ok", "登录成功");
    } catch (err) {
      appendLog("登录失败", { error: err.message });
      showToast("bad", `登录失败: ${err.message}`);
    } finally {
      setPending(loginBtn, false);
    }
  };
}

function bindArticles() {
  const createBtn = el("btn-create-article");
  const loadBtn = el("btn-load-articles");
  const detailBtn = el("btn-load-detail");
  const likeBtn = el("btn-like");
  const likeCountBtn = el("btn-like-count");

  createBtn.onclick = async () => {
    setPending(createBtn, true);
    try {
      const data = await request("/api/articles", {
        method: "POST",
        body: JSON.stringify(getArticlePayload()),
      });
      appendLog("发布文章成功", data);
      showToast("ok", "文章发布成功");
      loadBtn.click();
    } catch (err) {
      appendLog("发布文章失败", { error: err.message });
      showToast("bad", `发布失败: ${err.message}`);
    } finally {
      setPending(createBtn, false);
    }
  };

  loadBtn.onclick = async () => {
    setPending(loadBtn, true);
    try {
      const data = await request(articleQuery());
      renderArticles(data);
      appendLog("文章列表刷新", data.pagination || {});
      showToast("ok", "文章列表已刷新");
    } catch (err) {
      appendLog("拉取文章失败", { error: err.message });
      showToast("bad", `拉取失败: ${err.message}`);
    } finally {
      setPending(loadBtn, false);
    }
  };

  detailBtn.onclick = async () => {
    const id = el("detail-id").value.trim();
    if (!id) return showToast("warn", "请先输入文章 ID");
    setPending(detailBtn, true);
    try {
      const data = await request(`/api/articles/${id}`);
      dom.detailBox.textContent = JSON.stringify(data, null, 2);
      appendLog("查询文章详情", data);
      showToast("ok", "详情加载完成");
    } catch (err) {
      appendLog("查询详情失败", { error: err.message });
      showToast("bad", `详情失败: ${err.message}`);
    } finally {
      setPending(detailBtn, false);
    }
  };

  likeBtn.onclick = async () => {
    const id = el("detail-id").value.trim();
    if (!id) return showToast("warn", "请先输入文章 ID");
    setPending(likeBtn, true);
    try {
      const data = await request(`/api/articles/${id}/like`, { method: "POST" });
      appendLog("点赞结果", data);
      showToast("ok", `${data.message} (${data.likes})`);
      detailBtn.click();
    } catch (err) {
      appendLog("点赞失败", { error: err.message });
      showToast("bad", `点赞失败: ${err.message}`);
    } finally {
      setPending(likeBtn, false);
    }
  };

  likeCountBtn.onclick = async () => {
    const id = el("detail-id").value.trim();
    if (!id) return showToast("warn", "请先输入文章 ID");
    setPending(likeCountBtn, true);
    try {
      const data = await request(`/api/articles/${id}/like`);
      appendLog("点赞数", data);
      showToast("ok", `当前点赞数: ${data.likes}`);
    } catch (err) {
      appendLog("查询点赞数失败", { error: err.message });
      showToast("bad", `查询失败: ${err.message}`);
    } finally {
      setPending(likeCountBtn, false);
    }
  };

  el("btn-article-prev").onclick = () => {
    articlePage = Math.max(1, articlePage - 1);
    loadBtn.click();
  };
  el("btn-article-next").onclick = () => {
    articlePage += 1;
    loadBtn.click();
  };
}

function bindRates() {
  const createBtn = el("btn-create-rate");
  const loadBtn = el("btn-load-rates");

  createBtn.onclick = async () => {
    setPending(createBtn, true);
    try {
      const data = await request("/api/exchangeRates", {
        method: "POST",
        body: JSON.stringify({
          baseCurrency: el("base-currency").value.trim().toUpperCase(),
          quoteCurrency: el("quote-currency").value.trim().toUpperCase(),
          rate: Number(el("rate").value),
          source: el("rate-source").value.trim(),
        }),
      });
      appendLog("提交汇率成功", data);
      showToast("ok", "汇率提交成功");
      loadBtn.click();
    } catch (err) {
      appendLog("提交汇率失败", { error: err.message });
      showToast("bad", `提交失败: ${err.message}`);
    } finally {
      setPending(createBtn, false);
    }
  };

  loadBtn.onclick = async () => {
    setPending(loadBtn, true);
    try {
      const data = await request(rateQuery());
      renderRates(data);
      appendLog("汇率列表刷新", data.pagination || {});
      showToast("ok", "汇率列表已刷新");
    } catch (err) {
      appendLog("拉取汇率失败", { error: err.message });
      showToast("bad", `拉取失败: ${err.message}`);
    } finally {
      setPending(loadBtn, false);
    }
  };

  el("btn-rate-prev").onclick = () => {
    ratePage = Math.max(1, ratePage - 1);
    loadBtn.click();
  };
  el("btn-rate-next").onclick = () => {
    ratePage += 1;
    loadBtn.click();
  };

  el("btn-load-rate").onclick = () => loadBtn.click();
}

function init() {
  setToken(token);
  bindAuth();
  bindArticles();
  bindRates();
  el("btn-load-articles").click();
  el("btn-load-rates").click();
}

init();
