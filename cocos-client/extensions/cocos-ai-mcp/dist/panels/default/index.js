/* cocos-ai-mcp — minified bundle. Source available under separate license. */
'use strict';
"use strict";var i="cocos-ai-mcp",f=`
  <div class="panel">

    <header class="panel-header">
      <div class="title">
        <span class="brand-dot"></span>
        <h1>Cocos AI \u52A9\u624B</h1>
      </div>
      <div class="badge" id="status-badge">
        <span class="badge-dot" id="status-dot"></span>
        <span id="status">\u672A\u542F\u52A8</span>
      </div>
    </header>

    <!-- ======= MCP \u670D\u52A1 ======= -->
    <section class="card">
      <div class="card-head">
        <span class="card-icon">\u26A1</span>
        <span class="card-title">MCP \u670D\u52A1</span>
        <span class="card-meta" id="server-hint">\u672A\u542F\u52A8</span>
      </div>
      <div class="card-body">
        <div class="grid">
          <div class="field field-narrow">
            <span class="field-label">\u7AEF\u53E3</span>
            <input id="port" type="number" min="1024" max="65535" value="3000"/>
          </div>
          <div class="field field-grow"></div>
          <div class="actions">
            <button class="btn btn-primary" id="start">\u25B6 \u542F\u52A8</button>
            <button class="btn" id="stop" disabled>\u505C\u6B62</button>
            <button class="btn btn-ghost" id="reload" disabled title="\u6539\u5B8C\u6E90\u7801 + npm run build \u540E\u70B9\u8FD9\u91CC\uFF0C\u65E0\u9700\u91CD\u542F\u9879\u76EE\u7A97\u53E3">\u27F3 \u91CD\u8F7D</button>
          </div>
        </div>
        <div class="metrics">
          <div class="metric">
            <span class="metric-label">\u5DE5\u5177\u6570</span>
            <span class="metric-value" id="tool-count">\u2014</span>
          </div>
          <div class="metric">
            <span class="metric-label">\u91CD\u8F7D\u6B21\u6570</span>
            <span class="metric-value" id="reload-count">0</span>
          </div>
        </div>
      </div>
    </section>

    <!-- ======= \u56FE\u50CF\u751F\u6210 API ======= -->
    <section class="card">
      <div class="card-head">
        <span class="card-icon">\u{1F3A8}</span>
        <span class="card-title">\u56FE\u50CF\u751F\u6210 API</span>
        <span class="card-meta" id="api-status">\u672A\u914D\u7F6E</span>
      </div>
      <div class="card-body">
        <div class="field-row">
          <span class="field-label">Base URL</span>
          <input id="api-baseurl" type="text" placeholder="\u7559\u7A7A\u5219\u4E0D\u4FEE\u6539"/>
        </div>
        <div class="field-row">
          <span class="field-label">Model</span>
          <input id="api-model" type="text" placeholder="\u7559\u7A7A\u5219\u4E0D\u4FEE\u6539"/>
        </div>
        <div class="field-row">
          <span class="field-label">API Key</span>
          <input id="api-key" type="password" placeholder="\u7559\u7A7A\u5219\u4E0D\u4FEE\u6539"/>
        </div>
        <div class="actions actions-end">
          <span class="hint" id="api-hint">\u6240\u6709\u5B57\u6BB5\u90FD\u4E0D\u4F1A\u56DE\u663E\u5DF2\u5B58\u503C</span>
          <button class="btn btn-ghost" id="api-test">\u{1F50C} \u6D4B\u8BD5\u8FDE\u63A5</button>
          <button class="btn btn-primary" id="api-save">\u4FDD\u5B58\u5230 .env</button>
        </div>
      </div>
    </section>

    <!-- ======= \u7F16\u8F91\u5668\u8054\u8C03 ======= -->
    <section class="card">
      <div class="card-head">
        <span class="card-icon">\u{1F527}</span>
        <span class="card-title">\u7F16\u8F91\u5668\u8054\u8C03</span>
        <span class="card-meta">\u70B9\u4E86\u5C31\u628A\u54CD\u5E94\u8D34\u5230\u65E5\u5FD7</span>
      </div>
      <div class="card-body">
        <div class="actions">
          <button class="btn btn-ghost" id="diag-tree">\u573A\u666F\u6811</button>
          <button class="btn btn-ghost" id="diag-canvas">Canvas \u5C3A\u5BF8</button>
          <button class="btn btn-ghost" id="diag-assets">\u8D44\u6E90\u6458\u8981</button>
          <button class="btn btn-ghost" id="diag-tools">\u5DE5\u5177\u5217\u8868</button>
        </div>
        <div class="actions">
          <button class="btn btn-ghost" id="diag-preview-run">\u25B6 \u542F\u52A8\u9884\u89C8</button>
          <button class="btn btn-ghost" id="diag-screenshot">\u{1F4F8} \u622A\u9884\u89C8\u56FE</button>
          <button class="btn btn-ghost" id="diag-editor-logs">\u{1F4DC} \u7F16\u8F91\u5668\u65E5\u5FD7</button>
          <button class="btn btn-ghost" id="ping">\u5FC3\u8DF3</button>
          <button class="btn btn-ghost" id="clear">\u6E05\u7A7A\u65E5\u5FD7</button>
        </div>
      </div>
    </section>

    <!-- ======= AI \u8C03\u7528\u65F6\u95F4\u7EBF ======= -->
    <section class="card">
      <div class="card-head">
        <span class="card-icon">\u{1F4CA}</span>
        <span class="card-title">AI \u8C03\u7528\u65F6\u95F4\u7EBF</span>
        <span class="card-meta" id="timeline-meta">\u5B9E\u65F6\u89C2\u5BDF AI \u5728\u8C03\u4EC0\u4E48\u5DE5\u5177</span>
        <button class="btn btn-ghost btn-mini" id="timeline-clear" title="\u6E05\u7A7A buffer">\u{1F5D1} \u6E05\u7A7A</button>
      </div>
      <div id="timeline-rows" class="timeline-rows">
        <div class="timeline-empty">\u5C1A\u65E0\u8C03\u7528 \u2014 \u8BA9 AI \u8C03\u4E00\u4E2A cocos.* \u5DE5\u5177\u5C31\u4F1A\u5728\u8FD9\u91CC\u51FA\u73B0</div>
      </div>
    </section>

    <!-- ======= \u65E5\u5FD7 ======= -->
    <section class="card card-log">
      <div class="card-head">
        <span class="card-icon">\u{1F4DC}</span>
        <span class="card-title">\u8FD0\u884C\u65E5\u5FD7</span>
        <span class="card-meta">\u53EF\u9009\u4E2D\u590D\u5236</span>
        <button class="btn btn-ghost btn-mini" id="copy-log" title="\u590D\u5236\u5168\u90E8\u65E5\u5FD7\u5230\u526A\u8D34\u677F">\u{1F4CB} \u590D\u5236</button>
      </div>
      <pre id="output">// \u8FD9\u91CC\u4F1A\u663E\u793A\u8FD0\u884C\u65E5\u5FD7</pre>
    </section>

  </div>
`,v=`
  :host, .panel {
    --c-bg:        #1f1f23;
    --c-card:      #28282e;
    --c-card-hi:   #303039;
    --c-line:      #3a3a44;
    --c-text:      #e4e4e7;
    --c-text-mute: #94949c;
    --c-accent:    #4dabf7;
    --c-accent-hi: #5fb6ff;
    --c-ok:        #51cf66;
    --c-warn:      #fab005;
    --c-error:     #ff6b6b;
    --c-mono:      ui-monospace, SFMono-Regular, Menlo, monospace;
    --c-sans:      -apple-system, BlinkMacSystemFont, "PingFang SC", "Hiragino Sans GB", sans-serif;
  }

  .panel {
    height: 100%;
    box-sizing: border-box;
    padding: 12px;
    display: flex;
    flex-direction: column;
    gap: 10px;
    font-family: var(--c-sans);
    font-size: 12.5px;
    color: var(--c-text);
    background: var(--c-bg);
    overflow-y: auto;
  }

  /* ----- header ----- */
  .panel-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0 2px 6px;
    border-bottom: 1px solid var(--c-line);
  }
  .title { display: flex; align-items: center; gap: 8px; }
  .title h1 {
    margin: 0;
    font-size: 13.5px;
    font-weight: 600;
    letter-spacing: 0.2px;
  }
  .brand-dot {
    width: 8px; height: 8px;
    border-radius: 50%;
    background: linear-gradient(135deg, var(--c-accent), #845ef7);
    box-shadow: 0 0 8px rgba(77, 171, 247, 0.6);
  }

  .badge {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 3px 10px;
    background: var(--c-card);
    border: 1px solid var(--c-line);
    border-radius: 999px;
    font-size: 11px;
    color: var(--c-text-mute);
  }
  .badge-dot {
    width: 7px; height: 7px;
    border-radius: 50%;
    background: var(--c-text-mute);
    transition: background 200ms;
  }
  .badge.ok    .badge-dot { background: var(--c-ok); box-shadow: 0 0 6px var(--c-ok); }
  .badge.error .badge-dot { background: var(--c-error); box-shadow: 0 0 6px var(--c-error); }
  .badge.ok    span:not(.badge-dot) { color: var(--c-ok); }
  .badge.error span:not(.badge-dot) { color: var(--c-error); }

  .card-meta.ok    { color: var(--c-ok); }
  .card-meta.muted { color: var(--c-text-mute); }

  /* ----- card ----- */
  .card {
    background: var(--c-card);
    border: 1px solid var(--c-line);
    border-radius: 8px;
    overflow: hidden;
  }
  .card-head {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
    background: var(--c-card-hi);
    border-bottom: 1px solid var(--c-line);
    font-size: 11.5px;
  }
  .card-icon { font-size: 13px; opacity: 0.85; }
  .card-title {
    font-weight: 600;
    color: var(--c-text);
    letter-spacing: 0.3px;
  }
  .card-meta {
    margin-left: auto;
    font-family: var(--c-mono);
    font-size: 10.5px;
    color: var(--c-text-mute);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 60%;
  }
  .card-body {
    padding: 10px 12px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  /* ----- form layout ----- */
  .grid {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }
  .field {
    display: flex;
    flex-direction: column;
    gap: 3px;
  }
  .field-narrow { flex: 0 0 90px; }
  .field-grow   { flex: 1; }
  .field-label {
    font-size: 10.5px;
    color: var(--c-text-mute);
    letter-spacing: 0.4px;
    text-transform: uppercase;
  }

  .field-row {
    display: grid;
    grid-template-columns: 80px 1fr;
    align-items: center;
    gap: 10px;
  }
  .field-row .field-label {
    text-transform: none;
    text-align: right;
    font-size: 11px;
    color: var(--c-text-mute);
  }

  input[type="text"], input[type="number"], input[type="password"] {
    height: 26px;
    padding: 0 8px;
    border-radius: 5px;
    border: 1px solid var(--c-line);
    background: var(--c-bg);
    color: var(--c-text);
    font-family: var(--c-mono);
    font-size: 11.5px;
    transition: border-color 150ms, box-shadow 150ms;
    outline: none;
  }
  input:focus {
    border-color: var(--c-accent);
    box-shadow: 0 0 0 2px rgba(77, 171, 247, 0.15);
  }
  input:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  /* ----- buttons ----- */
  .actions {
    display: flex;
    gap: 6px;
    align-items: center;
    flex-wrap: wrap;
  }
  .actions-end { justify-content: flex-end; }
  .btn {
    height: 26px;
    padding: 0 12px;
    border: 1px solid var(--c-line);
    border-radius: 5px;
    background: var(--c-card-hi);
    color: var(--c-text);
    font-family: var(--c-sans);
    font-size: 11.5px;
    cursor: pointer;
    transition: background 150ms, border-color 150ms, transform 80ms;
    user-select: none;
  }
  .btn:hover:not(:disabled) {
    background: var(--c-line);
    border-color: var(--c-text-mute);
  }
  .btn:active:not(:disabled) { transform: translateY(1px); }
  .btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
  .btn-primary {
    background: var(--c-accent);
    border-color: var(--c-accent);
    color: #0a1628;
    font-weight: 600;
  }
  .btn-primary:hover:not(:disabled) {
    background: var(--c-accent-hi);
    border-color: var(--c-accent-hi);
  }
  .btn-ghost {
    background: transparent;
  }
  .btn-mini {
    height: 22px;
    padding: 0 8px;
    font-size: 10.5px;
    margin-left: auto;
  }

  /* ----- metrics ----- */
  .metrics {
    display: flex;
    gap: 10px;
    margin-top: 4px;
  }
  .metric {
    flex: 1;
    background: var(--c-card-hi);
    border: 1px solid var(--c-line);
    border-radius: 5px;
    padding: 6px 10px;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .metric-label {
    font-size: 10.5px;
    color: var(--c-text-mute);
    text-transform: uppercase;
    letter-spacing: 0.4px;
  }
  .metric-value {
    font-family: var(--c-mono);
    font-size: 13px;
    font-weight: 600;
    color: var(--c-accent-hi);
  }

  /* ----- hint ----- */
  .hint {
    flex: 1;
    font-size: 10.5px;
    color: var(--c-text-mute);
    font-family: var(--c-mono);
  }

  /* ----- timeline ----- */
  .timeline-rows {
    max-height: 180px;
    overflow-y: auto;
    background: var(--c-card);
    border-top: 1px solid var(--c-line);
    user-select: text;
    -webkit-user-select: text;
  }
  .timeline-empty {
    padding: 16px 12px;
    text-align: center;
    color: var(--c-text-mute);
    font-size: 11px;
    font-family: var(--c-mono);
  }
  .timeline-row {
    display: grid;
    grid-template-columns: 76px 1fr 60px;
    align-items: center;
    gap: 8px;
    padding: 6px 12px;
    font-family: var(--c-mono);
    font-size: 10.5px;
    border-bottom: 1px solid var(--c-line);
  }
  .timeline-row:last-child { border-bottom: none; }
  .timeline-row .t-time { color: var(--c-text-mute); }
  .timeline-row .t-name { color: var(--c-accent-hi); font-weight: 500; }
  .timeline-row .t-name + .t-args {
    color: var(--c-text-mute);
    font-size: 10px;
    margin-top: 2px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .timeline-row .t-name-args { min-width: 0; overflow: hidden; }
  .timeline-row .t-name-args .t-args {
    color: var(--c-text-mute);
    font-size: 10px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .timeline-row .t-dur { text-align: right; }
  .timeline-row .t-dur.fast    { color: var(--c-ok); }
  .timeline-row .t-dur.medium  { color: var(--c-warn); }
  .timeline-row .t-dur.slow    { color: var(--c-error); }
  .timeline-row .t-dur.pending { color: var(--c-text-mute); }

  /* ----- log ----- */
  .card-log { flex: 1; min-height: 100px; display: flex; flex-direction: column; }
  .card-log pre {
    flex: 1;
    margin: 0;
    padding: 10px 12px;
    background: #0e0e12;
    color: #b8e8b8;
    border: none;
    font-family: var(--c-mono);
    font-size: 11px;
    line-height: 1.55;
    overflow: auto;
    white-space: pre-wrap;
    word-break: break-word;
    /* Cocos panels disable user-select by default in their webview; re-enable here */
    user-select: text;
    -webkit-user-select: text;
    -moz-user-select: text;
    cursor: text;
  }
  /* Inputs should be selectable too (usually are, but be explicit) */
  input { user-select: text; -webkit-user-select: text; }
  /* Status / metric values worth copying (URL, port, paths) */
  .card-meta, .metric-value, .hint {
    user-select: text;
    -webkit-user-select: text;
  }
`;module.exports=Editor.Panel.define({template:f,style:v,$:{status:"#status",statusBadge:"#status-badge",statusDot:"#status-dot",port:"#port",start:"#start",stop:"#stop",reload:"#reload",serverHint:"#server-hint",toolCount:"#tool-count",reloadCount:"#reload-count",apiStatus:"#api-status",apiBaseUrl:"#api-baseurl",apiModel:"#api-model",apiKey:"#api-key",apiSave:"#api-save",apiTest:"#api-test",apiHint:"#api-hint",diagTree:"#diag-tree",diagCanvas:"#diag-canvas",diagAssets:"#diag-assets",diagTools:"#diag-tools",diagPreviewRun:"#diag-preview-run",diagScreenshot:"#diag-screenshot",diagEditorLogs:"#diag-editor-logs",ping:"#ping",clear:"#clear",copyLog:"#copy-log",timelineRows:"#timeline-rows",timelineMeta:"#timeline-meta",timelineClear:"#timeline-clear",output:"#output"},methods:{setStatus(e,o="idle"){let p=this.$.status,c=this.$.statusBadge;p&&(p.textContent=e),c&&(c.classList.remove("ok","error"),o==="ok"?c.classList.add("ok"):o==="error"&&c.classList.add("error"))},appendOutput(e){let o=this.$.output;if(!o)return;let p=new Date().toLocaleTimeString();o.textContent=`[${p}] ${e}
${o.textContent??""}`.trim()},applyServerStatus(e){let o=this.$.start,p=this.$.stop,c=this.$.reload,t=this.$.port,s=this.$.serverHint,a=this.$.reloadCount;o&&(o.disabled=e.running),p&&(p.disabled=!e.running),c&&(c.disabled=!e.running),t&&(t.disabled=e.running),s&&(e.running&&e.url?s.textContent=e.url:e.lastError?s.textContent=`error: ${e.lastError}`:s.textContent="\u672A\u542F\u52A8"),a&&typeof e.reloadCount=="number"&&(a.textContent=String(e.reloadCount)),this.setStatus(e.running?"\u8FD0\u884C\u4E2D":e.lastError?"\u9519\u8BEF":"\u672A\u542F\u52A8",e.running?"ok":e.lastError?"error":"idle")},async refreshServerStatus(){try{let e=await Editor.Message.request(i,"get-server-status");this.applyServerStatus(e)}catch(e){this.appendOutput(`\u72B6\u6001\u8BFB\u53D6\u5931\u8D25\uFF1A${e instanceof Error?e.message:e}`)}},async refreshServerInfo(){try{let e=await Editor.Message.request(i,"get-server-info");this.applyServerStatus(e.status);let o=this.$.toolCount;o&&(o.textContent=e.toolCount!=null?String(e.toolCount):"\u2014")}catch(e){this.appendOutput(`info fetch failed: ${e instanceof Error?e.message:e}`)}},async refreshApiStatus(){try{let e=await Editor.Message.request(i,"get-image-api-status"),o=this.$.apiStatus;o&&(o.textContent=e.configured?"\u5DF2\u914D\u7F6E":"\u672A\u914D\u7F6E",o.className=e.configured?"ok":"muted")}catch(e){this.appendOutput(`api status fetch failed: ${e instanceof Error?e.message:e}`)}}},async ready(){this.appendOutput(`\u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500 \u9762\u677F\u5C31\u7EEA (${i}) \u2500\u2500\u2500\u2500\u2500\u2500\u2500\u2500`),await this.refreshServerStatus(),await this.refreshServerInfo(),await this.refreshApiStatus();try{let t=await Editor.Message.request(i,"get-server-info"),s=await Editor.Message.request(i,"get-image-api-status"),a=[`\u670D\u52A1\u72B6\u6001: ${t.status.running?"\u8FD0\u884C\u4E2D \u2192 "+t.status.url:"\u672A\u542F\u52A8"}`,t.status.running?`\u5DE5\u5177\u6570: ${t.toolCount??"?"}`:null,t.status.running?`\u91CD\u8F7D\u6B21\u6570: ${t.status.reloadCount??0}`:null,`\u56FE\u50CF API: ${s.configured?`\u5DF2\u914D\u7F6E (key ${s.keyLength}ch)`:"\u672A\u914D\u7F6E"}`,`\u9879\u76EE: ${Editor.Project.name??"unknown"}`].filter(n=>n!==null);for(let n of a)this.appendOutput(`  \xB7 ${n}`)}catch{}this.$.start?.addEventListener("click",async()=>{let t=this.$.port,s=t?Number(t.value):3e3;this.appendOutput(`\u6B63\u5728\u542F\u52A8\u670D\u52A1 :${s} \u2026`);try{let a=await Editor.Message.request(i,"start-server",s);this.applyServerStatus(a),a.running?(this.appendOutput(`\u670D\u52A1\u5DF2\u542F\u52A8 \u2192 ${a.url}`),await this.refreshServerInfo()):this.appendOutput(`\u542F\u52A8\u5931\u8D25 \u2192 ${a.lastError??"\u672A\u77E5\u9519\u8BEF"}`)}catch(a){this.appendOutput(`\u542F\u52A8\u5931\u8D25\uFF1A${a instanceof Error?a.message:a}`)}}),this.$.stop?.addEventListener("click",async()=>{this.appendOutput("\u6B63\u5728\u505C\u6B62\u670D\u52A1 \u2026");try{let t=await Editor.Message.request(i,"stop-server");this.applyServerStatus(t),this.appendOutput("\u670D\u52A1\u5DF2\u505C\u6B62")}catch(t){this.appendOutput(`\u505C\u6B62\u5931\u8D25\uFF1A${t instanceof Error?t.message:t}`)}}),this.$.reload?.addEventListener("click",async()=>{this.appendOutput("\u70ED\u91CD\u8F7D\uFF08\u6E05 require \u7F13\u5B58 + \u91CD\u542F\u670D\u52A1\uFF09\u2026");try{let t=await Editor.Message.request(i,"reload-server");this.applyServerStatus(t),await this.refreshServerInfo(),this.appendOutput(`\u91CD\u8F7D\u5B8C\u6210\uFF08\u7B2C ${t.reloadCount??1} \u6B21\uFF09`)}catch(t){this.appendOutput(`\u91CD\u8F7D\u5931\u8D25\uFF1A${t instanceof Error?t.message:t}`)}}),this.$.apiTest?.addEventListener("click",async()=>{let t=this.$.apiHint;t&&(t.textContent="\u6D4B\u8BD5\u4E2D\u2026"),this.appendOutput("\u25B8 \u6D4B\u8BD5\u56FE\u50CF API\uFF08GET /models\uFF09\u2026");try{let s=await Editor.Message.request(i,"test-image-api");s.ok?(this.appendOutput([`\u2713 \u8FDE\u901A (HTTP ${s.statusCode}, ${s.latencyMs}ms)`,`  \xB7 \u4E2D\u8F6C\u5217\u51FA ${s.modelCount} \u4E2A model`,`  \xB7 \u914D\u7F6E\u7684 model\u300C${s.configuredModel}\u300D${s.configuredModelAvailable?"\u2713 \u5728\u5217\u8868\u91CC":"\u26A0 \u4E0D\u5728\u5217\u8868\u91CC\uFF08\u53EF\u80FD\u4ECD\u53EF\u7528\uFF0C\u4F46\u4E2D\u8F6C\u672A\u516C\u5F00\u5E7F\u64AD\u8BE5 ID\uFF09"}`,s.sampleImageModels&&s.sampleImageModels.length?`  \xB7 \u53EF\u7528\u56FE\u50CF model \u793A\u4F8B\uFF1A${s.sampleImageModels.join(", ")}`:null].filter(a=>a!==null).join(`
`)),t&&(t.textContent=`\u8FDE\u901A ${s.latencyMs}ms`)):(this.appendOutput(`\u2717 \u6D4B\u8BD5\u5931\u8D25\uFF1A${s.error}`),t&&(t.textContent="\u6D4B\u8BD5\u5931\u8D25"))}catch(s){this.appendOutput(`\u2717 \u6D4B\u8BD5\u5F02\u5E38\uFF1A${s instanceof Error?s.message:s}`),t&&(t.textContent="\u6D4B\u8BD5\u5F02\u5E38")}}),this.$.apiSave?.addEventListener("click",async()=>{let t=this.$.apiBaseUrl,s=this.$.apiModel,a=this.$.apiKey,n=this.$.apiHint,r=t?.value.trim()||void 0,d=s?.value.trim()||void 0,g=a?.value.trim()||void 0;if(!r&&!d&&!g){n&&(n.textContent="\u4E09\u4E2A\u5B57\u6BB5\u90FD\u4E3A\u7A7A");return}n&&(n.textContent="\u4FDD\u5B58\u4E2D\u2026");try{let l=await Editor.Message.request(i,"save-image-api-settings",{baseUrl:r,model:d,apiKey:g,reloadAfter:!0});a&&(a.value=""),this.appendOutput(`\u5DF2\u5199\u5165 ${l.path}\uFF08${l.written} \u884C\uFF09${l.reloaded?"\uFF0Cserver \u5DF2\u70ED\u91CD\u8F7D":""}`),n&&(n.textContent="\u5DF2\u4FDD\u5B58"),await this.refreshApiStatus(),await this.refreshServerInfo()}catch(l){n&&(n.textContent="\u4FDD\u5B58\u5931\u8D25"),this.appendOutput(`\u4FDD\u5B58\u5931\u8D25\uFF1A${l instanceof Error?l.message:l}`)}});let e=async(t,s,a={})=>{this.appendOutput(`\u25B8 ${t} (${s})\u2026`);try{let n=await Editor.Message.request(i,"run-diagnostic",{name:s,args:a}),r=typeof n=="string"?n:JSON.stringify(n,null,2),d=r.length>1500?r.slice(0,1500)+`
  \u2026(+${r.length-1500} chars)`:r;this.appendOutput(`\u2713 ${t} \u2192
${d}`)}catch(n){this.appendOutput(`\u2717 ${t} \u2192 ${n instanceof Error?n.message:n}`)}};this.$.diagTree?.addEventListener("click",async()=>{await e("\u573A\u666F\u6811","cocos.scene.tree",{includeComponents:!0})}),this.$.diagCanvas?.addEventListener("click",async()=>{await e("Canvas \u5C3A\u5BF8","cocos.scene.canvas_info",{})}),this.$.diagAssets?.addEventListener("click",async()=>{await e("\u8D44\u6E90\u6458\u8981","cocos.asset.list_internal",{limit:5})}),this.$.diagTools?.addEventListener("click",async()=>{this.appendOutput("\u25B8 \u5DE5\u5177\u5217\u8868\u2026");try{let t=await Editor.Message.request(i,"get-server-info");if(!t.status.running||!t.status.url){this.appendOutput("\u2717 \u670D\u52A1\u672A\u542F\u52A8");return}let r=((await(await fetch(t.status.url,{method:"POST",headers:{"Content-Type":"application/json",Accept:"application/json, text/event-stream"},body:JSON.stringify({jsonrpc:"2.0",id:1,method:"tools/list",params:{}})})).text()).match(/"name":"(cocos\.[^"]+)"/g)??[]).map(l=>l.replace(/"name":"|"$/g,"")).sort(),d={};for(let l of r){let u=l.split(".").slice(0,2).join(".");(d[u]=d[u]??[]).push(l)}let g=Object.entries(d).map(([l,u])=>`  ${l} (${u.length}): ${u.map(h=>h.split(".").pop()).join(", ")}`).join(`
`);this.appendOutput(`\u2713 \u5DE5\u5177\u5217\u8868 (${r.length} \u4E2A across ${Object.keys(d).length} \u5BB6\u65CF) \u2192
${g}`)}catch(t){this.appendOutput(`\u2717 \u5DE5\u5177\u5217\u8868 \u2192 ${t instanceof Error?t.message:t}`)}}),this.$.diagPreviewRun?.addEventListener("click",async()=>{await e("\u542F\u52A8\u9884\u89C8","cocos.preview.run",{})}),this.$.diagScreenshot?.addEventListener("click",async()=>{this.appendOutput("\u25B8 \u622A\u9884\u89C8\u56FE\u2026");try{let t=await Editor.Message.request(i,"screenshot-preview-to-file",{});this.appendOutput(`\u2713 \u622A\u56FE\u4FDD\u5B58\u5230 \u2192 ${t.path} (${t.sizeBytes} bytes)`)}catch(t){this.appendOutput(`\u2717 \u622A\u56FE\u5931\u8D25 \u2192 ${t instanceof Error?t.message:t}`)}}),this.$.diagEditorLogs?.addEventListener("click",async()=>{this.appendOutput("\u25B8 \u7F16\u8F91\u5668\u65E5\u5FD7\uFF08\u6700\u8FD1 15 \u6761\uFF09\u2026");try{let t=await Editor.Message.request(i,"read-project-logs",{limit:15});if(t.length===0)this.appendOutput("\u2713 \u7F16\u8F91\u5668\u65E5\u5FD7 \u2192 (\u7A7A)");else{let s=t.map(a=>`  [${a.level}] ${a.time?a.time+" ":""}${a.message.slice(0,200)}`);this.appendOutput(`\u2713 \u7F16\u8F91\u5668\u65E5\u5FD7 \u2192
${s.join(`
`)}`)}}catch(t){this.appendOutput(`\u2717 \u7F16\u8F91\u5668\u65E5\u5FD7 \u2192 ${t instanceof Error?t.message:t}`)}}),this.$.ping?.addEventListener("click",async()=>{this.setStatus("\u5FC3\u8DF3\u4E2D\u2026");try{let t=await Editor.Message.request(i,"ping");this.appendOutput(`\u2713 \u5FC3\u8DF3 \u2192 pong @ ${t.at}`),await this.refreshServerInfo()}catch(t){this.appendOutput(`\u2717 \u5FC3\u8DF3 \u2192 ${t instanceof Error?t.message:t}`),this.setStatus("\u9519\u8BEF","error")}}),this.$.clear?.addEventListener("click",()=>{let t=this.$.output;t&&(t.textContent="// \u5DF2\u6E05\u7A7A")});let o=t=>{let s=this.$.timelineRows,a=this.$.timelineMeta;if(!s)return;if(t.length===0){s.innerHTML='<div class="timeline-empty">\u5C1A\u65E0\u8C03\u7528 \u2014 \u8BA9 AI \u8C03\u4E00\u4E2A cocos.* \u5DE5\u5177\u5C31\u4F1A\u5728\u8FD9\u91CC\u51FA\u73B0</div>',a&&(a.textContent="\u5B9E\u65F6\u89C2\u5BDF AI \u5728\u8C03\u4EC0\u4E48\u5DE5\u5177");return}let n=t.map(r=>{let d=new Date(r.ts).toLocaleTimeString(),g=r.durationMs<0?"pending":r.durationMs<200?"fast":r.durationMs<1500?"medium":"slow",l=r.durationMs<0?"\u2026":`${r.durationMs}ms`,u=r.name.replace(/[<>&]/g,m=>({"<":"&lt;",">":"&gt;","&":"&amp;"})[m]??m),h=r.argsPreview.replace(/[<>&]/g,m=>({"<":"&lt;",">":"&gt;","&":"&amp;"})[m]??m);return`<div class="timeline-row"><span class="t-time">${d}</span><span class="t-name-args"><span class="t-name">${u}</span> <span class="t-args">${h}</span></span><span class="t-dur ${g}">${l}</span></div>`}).join("");s.innerHTML=n,a&&(a.textContent=`${t.length} \u6B21\u8C03\u7528 \xB7 \u81EA\u52A8\u5237\u65B0`)},p=null,c=async()=>{try{let t=await Editor.Message.request(i,"get-recent-tool-calls",{limit:30});o(t??[])}catch{}};c(),p=setInterval(()=>{c()},2e3),this._pollTimer=p,this.$.timelineClear?.addEventListener("click",async()=>{try{await Editor.Message.request(i,"clear-tool-call-buffer"),await c()}catch(t){this.appendOutput(`\u2717 \u6E05\u7A7A\u65F6\u95F4\u7EBF \u2192 ${t instanceof Error?t.message:t}`)}}),this.$.copyLog?.addEventListener("click",async()=>{let t=this.$.output;if(!t)return;let s=t.textContent??"";try{if(navigator?.clipboard?.writeText)await navigator.clipboard.writeText(s);else{let n=document.createElement("textarea");n.value=s,n.style.position="fixed",n.style.left="-9999px",document.body.appendChild(n),n.select(),document.execCommand("copy"),document.body.removeChild(n)}let a=this.$.copyLog;if(a){let n=a.textContent;a.textContent="\u2713 \u5DF2\u590D\u5236",setTimeout(()=>{a.textContent==="\u2713 \u5DF2\u590D\u5236"&&(a.textContent=n??"\u{1F4CB} \u590D\u5236")},1200)}}catch(a){this.appendOutput(`\u2717 \u590D\u5236\u5931\u8D25 \u2192 ${a instanceof Error?a.message:a}`)}})},beforeClose(){return!0},close(){let e=this._pollTimer;e&&clearInterval(e),console.log(`[${i}] panel closed`)}});
