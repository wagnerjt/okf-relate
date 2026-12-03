// Copyright 2026 abcubed3. Adapted from github.com/abcubed3/okf MCP Apps (Apache-2.0); modified for OKF-Relate.
(function (global) {
  'use strict';

  function hasOwn(obj, key) {
    return Boolean(obj) && Object.prototype.hasOwnProperty.call(obj, key);
  }

  function esc(s) {
    if (s == null) return '';
    return String(s)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function safeDecodeURIComponent(s) {
    try {
      return decodeURIComponent(s);
    } catch (_) {
      return s;
    }
  }

  function stripHrefForConcept(href) {
    var s = String(href || '').trim();
    if (!s) return '';
    if (s.toLowerCase().indexOf('okf://concept/') === 0) {
      s = s.slice('okf://concept/'.length);
    }
    s = s.split('#')[0].split('?')[0];
    s = safeDecodeURIComponent(s);
    return s.replace(/\.md$/i, '');
  }

  function resolveConceptId(path, fromId, conceptsMap) {
    if (!path || !conceptsMap) return null;
    if (path.charAt(0) === '/') {
      var rootId = path.replace(/^\/+/, '');
      return hasOwn(conceptsMap, rootId) ? rootId : null;
    }
    if (fromId) {
      var parts = fromId.split('/');
      parts.pop();
      var hparts = path.split('/');
      var res = parts.slice();
      for (var i = 0; i < hparts.length; i++) {
        var p = hparts[i];
        if (p === '..') {
          res.pop();
        } else if (p && p !== '.') {
          res.push(p);
        }
      }
      var resolved = res.join('/');
      if (hasOwn(conceptsMap, resolved)) return resolved;
    }
    if (hasOwn(conceptsMap, path)) return path;
    var norm = path.replace(/^\.\//, '');
    if (hasOwn(conceptsMap, norm)) return norm;
    var keys = Object.keys(conceptsMap);
    for (var j = 0; j < keys.length; j++) {
      var cid = keys[j];
      if (cid === norm || cid.endsWith('/' + norm)) return cid;
    }
    return null;
  }

  function deriveTrustTier(fm) {
    if (!fm || !Array.isArray(fm.verified) || fm.verified.length === 0) {
      return 'unverified';
    }
    var genTime = null;
    if (fm.generated && fm.generated.at) {
      var parsedGen = Date.parse(fm.generated.at);
      if (isNaN(parsedGen)) return 'unverified';
      genTime = parsedGen;
    }
    var hasMachine = false;
    for (var i = 0; i < fm.verified.length; i++) {
      var v = fm.verified[i];
      var by = v && v.by ? String(v.by).trim() : '';
      if (!by) continue;
      if (genTime !== null) {
        var verTime = v.at ? Date.parse(v.at) : NaN;
        if (isNaN(verTime) || verTime < genTime) continue;
      }
      if (by.toLowerCase().indexOf('human:') === 0) return 'human-reviewed';
      hasMachine = true;
    }
    return hasMachine ? 'machine-confirmed' : 'unverified';
  }

  function extractInlineComputation(body) {
    var lines = String(body || '').replace(/\r\n?/g, '\n').split('\n');
    var inSection = false;
    var inFence = false;
    var fenceLines = [];
    for (var i = 0; i < lines.length; i++) {
      var trimmed = lines[i].trim();
      if (!inFence && trimmed.charAt(0) === '#') {
        var heading = trimmed.replace(/^#+\s*/, '').trim().toLowerCase();
        if (heading === 'computation') {
          inSection = true;
          continue;
        }
        if (inSection) break;
      }
      if (!inSection) continue;
      if (trimmed.indexOf('```') === 0) {
        if (inFence) return fenceLines.join('\n').trim();
        inFence = true;
        continue;
      }
      if (inFence) fenceLines.push(lines[i]);
    }
    return '';
  }

  function normalizeConcept(raw, graphNode) {
    var r = raw || {};
    var fm = r.frontmatter || {};
    var node = graphNode || {};
    var status = (fm.status || node.status || '').toLowerCase();
    var supersededBy = fm.superseded_by || fm.supersededBy || node.superseded_by || '';
    var staleAfter = fm.stale_after || fm.staleAfter || node.stale_after || '';
    var trustTier = r.trust_tier || fm.trust_tier || fm.trustTier || node.trust_tier || deriveTrustTier(fm);
    var body = r.body || '';
    var conceptType = fm.type || node.type || '';
    var typeLower = String(conceptType).trim().toLowerCase();
    var isAttestationType = typeLower === 'attested computation' || typeLower === 'attestation';
    var inlineComp = isAttestationType ? extractInlineComputation(body) : '';
    var legacyAttQuery = fm.attestation && fm.attestation.query ? String(fm.attestation.query).trim() : '';
    var resolvedQuery = r.resolved_query || legacyAttQuery || inlineComp || '';
    return {
      id: r.id || node.id || '',
      path: r.path || '',
      type: conceptType,
      title: fm.title || node.title || r.id || '',
      description: fm.description || node.description || '',
      resource: fm.resource || '',
      tags: Array.isArray(fm.tags) ? fm.tags : (Array.isArray(node.tags) ? node.tags : []),
      status: status,
      supersededBy: supersededBy,
      staleAfter: staleAfter,
      trustTier: trustTier,
      verified: Array.isArray(fm.verified) ? fm.verified : [],
      sources: Array.isArray(fm.sources) ? fm.sources : [],
      citations: Array.isArray(r.citations) ? r.citations : [],
      runtime: fm.runtime || (fm.attestation && fm.attestation.executor) || node.runtime || '',
      parameters: Array.isArray(fm.parameters) ? fm.parameters : [],
      computationPath: isAttestationType ? (fm.computation || '') : '',
      executor: isAttestationType ? (fm.executor || null) : null,
      attester: isAttestationType ? (fm.attester || null) : null,
      attestation: fm.attestation || null,
      sanctionedQuery: resolvedQuery,
      body: body,
      rawMarkdown: r._rawMarkdown || '',
    };
  }

  // Export testable pure helpers for Node smoke checks without DOM.
  if (typeof module !== 'undefined' && module.exports) {
    module.exports = {
      esc: esc,
      stripHrefForConcept: stripHrefForConcept,
      resolveConceptId: resolveConceptId,
      deriveTrustTier: deriveTrustTier,
      normalizeConcept: normalizeConcept,
    };
  }
  if (typeof document === 'undefined') {
    return;
  }

  var bridge = global.OKFMCPBridge;
  var md = global.OKFMarkdown;

  var state = {
    bundleTitle: 'OKF Bundle',
    okfVersion: '',
    logMarkdown: '',
    conceptsById: {},
    edges: [],
    backlinks: {},
    types: [],
    tags: [],
    activeConceptId: null,
    activeConceptDetail: null,
    conceptCache: {},
    searchMatchIds: null,
    lastToolInputArgs: null,
    graph: null,
  };

  var pendingCount = 0;
  var streamPendingActive = false;
  var conceptReqSeq = 0;
  var rawReqSeq = 0;

  function showToast(msg, isErr) {
    var el = document.getElementById('toast-banner');
    if (!el) return;
    el.textContent = msg;
    el.className = isErr ? 'toast-banner error' : 'toast-banner';
    el.hidden = false;
    clearTimeout(showToast._timer);
    showToast._timer = setTimeout(function () { el.hidden = true; }, 3500);
  }

  function setPending(isPending, label) {
    var badge = document.getElementById('pending-badge');
    if (isPending) {
      pendingCount++;
    } else {
      pendingCount = Math.max(0, pendingCount - 1);
    }
    if (!badge) return;
    badge.hidden = pendingCount === 0;
    if (isPending && label) badge.textContent = label;
  }

  function isResultError(res) {
    return Boolean(res && res.isError);
  }

  function canUseCapability(cap) {
    if (!global.parent || global.parent === global || !bridge.isConnected()) {
      return true;
    }
    return bridge.hasCapability(cap);
  }

  function applyCapabilityGating() {
    document.querySelectorAll('[data-cap]').forEach(function (el) {
      var cap = el.getAttribute('data-cap');
      el.hidden = !canUseCapability(cap);
    });
  }

  function extractStructured(result) {
    if (!result) return null;
    if (result.structuredContent && typeof result.structuredContent === 'object') {
      return result.structuredContent;
    }
    if (Array.isArray(result.content) && result.content[0] && result.content[0].text) {
      try {
        return JSON.parse(result.content[0].text);
      } catch (_) {
        return null;
      }
    }
    return null;
  }

  function extractText(result) {
    if (!result || !Array.isArray(result.content)) return '';
    return result.content.map(function (c) { return c.text || ''; }).join('\n');
  }

  function handleHostActionResult(res, successMsg, fallbackErrMsg) {
    if (isResultError(res)) {
      showToast(extractText(res) || fallbackErrMsg, true);
      return;
    }
    showToast(successMsg);
  }

  function bindMarkdownLinks(containerEl, fromConceptId) {
    containerEl.querySelectorAll('a.okf-link[data-okf-href]').forEach(function (a) {
      a.addEventListener('click', function (ev) {
        ev.preventDefault();
        var href = a.getAttribute('data-okf-href') || '';
        if (/^https?:\/\//i.test(href)) {
          bridge.openLink(href)
            .then(function (res) {
              if (isResultError(res)) {
                showToast(extractText(res) || 'Host declined to open link.', true);
              }
            })
            .catch(function (err) {
              showToast(err.message, true);
            });
          return;
        }
        if (/^hub:\/\//i.test(href)) {
          showToast('Hub URI cannot be opened directly in MCP App: ' + href, true);
          return;
        }
        if (href.charAt(0) === '#') return;
        var stripped = stripHrefForConcept(href);
        var targetId = resolveConceptId(stripped, fromConceptId, state.conceptsById);
        if (targetId) {
          inspectConcept(targetId);
        } else {
          showToast('Concept target not found: ' + href, true);
        }
      });
    });

    containerEl.querySelectorAll('a.okf-fn-link[data-fn]').forEach(function (a) {
      a.addEventListener('click', function (ev) {
        ev.preventDefault();
        var fid = a.getAttribute('data-fn') || '';
        var href = a.getAttribute('href') || '';
        var target = null;
        if (href.charAt(0) === '#') {
          var targetId = href.slice(1);
          var safeSel = targetId.replace(/["\\]/g, '\\$&');
          target = containerEl.querySelector('[id="' + safeSel + '"]') ||
            document.getElementById(targetId);
        }
        if (!target && fid) {
          var provList = document.getElementById('provenance-list');
          if (provList) {
            target = provList.querySelector('[data-source-id="' + fid.replace(/["\\]/g, '\\$&') + '"]');
          }
        }
        if (target && typeof target.scrollIntoView === 'function') {
          target.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
        }
      });
    });
  }

  function renderActiveBacklinks(conceptId) {
    var blSec = document.getElementById('detail-backlinks');
    var blList = document.getElementById('backlinks-list');
    if (!blSec || !blList) return;
    var bl = (conceptId && state.backlinks[conceptId]) || [];
    if (bl.length > 0) {
      blSec.hidden = false;
      blList.innerHTML = bl.map(function (fid) {
        var fc = state.conceptsById[fid];
        return '<li><button type="button" class="chip-btn" data-id="' + esc(fid) + '">' + esc((fc && fc.title) || fid) + '</button></li>';
      }).join('');
      blList.querySelectorAll('.chip-btn[data-id]').forEach(function (btn) {
        btn.addEventListener('click', function () {
          inspectConcept(btn.getAttribute('data-id'));
        });
      });
    } else {
      blSec.hidden = true;
      blList.innerHTML = '';
    }
  }

  function hydrateGraphPayload(payload) {
    if (!payload) return;
    state.bundleTitle = payload.title || 'OKF Bundle';
    state.okfVersion = payload.okf_version || '';
    state.logMarkdown = payload.log_markdown || '';
    state.conceptsById = Object.create(null);
    state.edges = Array.isArray(payload.edges) ? payload.edges : [];
    state.backlinks = Object.create(null);
    state.types = Array.isArray(payload.types) ? payload.types : [];
    state.tags = Array.isArray(payload.tags) ? payload.tags : [];

    var nodes = Array.isArray(payload.nodes) ? payload.nodes : [];
    nodes.forEach(function (n) {
      state.conceptsById[n.id] = n;
    });
    state.edges.forEach(function (e) {
      if (!hasOwn(state.backlinks, e.to)) state.backlinks[e.to] = [];
      state.backlinks[e.to].push(e.from);
    });

    document.getElementById('bundle-name').textContent = state.bundleTitle;
    var verEl = document.getElementById('bundle-version');
    if (state.okfVersion) {
      verEl.textContent = 'OKF v' + state.okfVersion;
      verEl.hidden = false;
    } else {
      verEl.hidden = true;
    }

    populateSelectors(nodes);
    if (state.graph) {
      state.graph.setData(nodes, state.edges, document.getElementById('exp-layout-select').value);
    }
    applyExplorerFilters();

    if (state.activeConceptId) {
      renderActiveBacklinks(state.activeConceptId);
      if (state.graph) state.graph.setActive(state.activeConceptId);
      document.querySelectorAll('#exp-nav-tree .nav-item').forEach(function (el) {
        el.classList.toggle('active', el.getAttribute('data-id') === state.activeConceptId);
      });
    }
  }

  function populateSelectors(nodes) {
    function fillSelect(id, items, defaultLabel) {
      var sel = document.getElementById(id);
      if (!sel) return;
      var cur = sel.value;
      sel.innerHTML = '<option value="">' + esc(defaultLabel) + '</option>' +
        items.map(function (v) { return '<option value="' + esc(v) + '">' + esc(v) + '</option>'; }).join('');
      if (items.indexOf(cur) !== -1) sel.value = cur;
    }

    fillSelect('exp-filter-type', state.types, 'All types');
    fillSelect('exp-filter-tag', state.tags, 'All tags');
  }

  function applyExplorerFilters() {
    var q = (document.getElementById('exp-search').value || '').trim().toLowerCase();
    var fType = document.getElementById('exp-filter-type').value;
    var fTag = document.getElementById('exp-filter-tag').value;
    var fStatus = document.getElementById('exp-filter-status').value;
    var fTrust = document.getElementById('exp-filter-trust').value;
    var hideDep = document.getElementById('exp-exclude-deprecated').checked;

    var visible = Object.create(null);
    var groups = Object.create(null);
    var count = 0;

    Object.keys(state.conceptsById).sort().forEach(function (id) {
      var c = state.conceptsById[id];
      var status = (c.status || '').toLowerCase();
      var effectiveStatus = status || 'stable';
      var trust = (c.trust_tier || 'unverified').toLowerCase();
      if (state.searchMatchIds && !hasOwn(state.searchMatchIds, id)) return;
      if (hideDep && status === 'deprecated') return;
      if (fType && c.type !== fType) return;
      if (fTag && (!Array.isArray(c.tags) || c.tags.indexOf(fTag) === -1)) return;
      if (fStatus && effectiveStatus !== fStatus) return;
      if (fTrust && trust !== fTrust) return;
      if (q && !state.searchMatchIds) {
        var hay = (id + ' ' + (c.title || '') + ' ' + (c.description || '') + ' ' + (c.tags || []).join(' ')).toLowerCase();
        if (hay.indexOf(q) === -1) return;
      }
      visible[id] = true;
      count++;
      var grp = c.type || 'Other';
      if (!hasOwn(groups, grp)) groups[grp] = [];
      groups[grp].push(c);
    });

    document.getElementById('exp-count').textContent = count + (count === 1 ? ' concept' : ' concepts');

    var nav = document.getElementById('exp-nav-tree');
    nav.innerHTML = Object.keys(groups).sort().map(function (gName) {
      var dot = global.OKFGraph.typeColor(gName);
      var lis = groups[gName].map(function (c) {
        var cls = 'nav-item' + (state.activeConceptId === c.id ? ' active' : '');
        var lblCls = 'nav-item-label' + ((c.status || '').toLowerCase() === 'deprecated' ? ' nav-item-deprecated' : '');
        return '<li class="' + cls + '" data-id="' + esc(c.id) + '" tabindex="0" role="button">' +
          '<span class="' + lblCls + '" title="' + esc(c.id) + '">' + esc(c.title || c.id) + '</span>' +
          '</li>';
      }).join('');
      return '<div class="nav-group-title"><span class="nav-dot" style="background:' + dot + '"></span>' + esc(gName) + '</div><ul class="nav-list">' + lis + '</ul>';
    }).join('');

    nav.querySelectorAll('.nav-item[data-id]').forEach(function (item) {
      function activate() {
        inspectConcept(item.getAttribute('data-id'));
      }
      item.addEventListener('click', activate);
      item.addEventListener('keydown', function (ev) {
        if (ev.key === 'Enter' || ev.key === ' ') {
          ev.preventDefault();
          activate();
        }
      });
    });

    if (state.graph) {
      state.graph.setVisibleIds(visible);
    }
  }

  function formatResourceRefHTML(ref) {
    var val = String(ref || '').trim();
    if (!val) return '';
    if (/^https?:\/\//i.test(val)) {
      return '<a href="#" class="okf-link" data-okf-href="' + esc(val) + '">' + esc(val) + '</a>';
    }
    var resolved = resolveConceptId(stripHrefForConcept(val), '', state.conceptsById);
    if (resolved) {
      return '<a href="#" class="okf-link" data-okf-href="' + esc(val) + '"><code>' + esc(val) + '</code></a>';
    }
    return '<code>' + esc(val) + '</code>';
  }

  function renderAttestationCardHTML(c, uidPrefix) {
    var hasAtt = Boolean(c.runtime || c.sanctionedQuery || c.computationPath || c.executor || c.attester || c.attestation);
    if (!hasAtt) return '';

    var execRes = (c.executor && c.executor.resource) || (c.attestation && c.attestation.executor) || '';
    var attRes = (c.attester && c.attester.resource) || (c.attestation && c.attestation.attester) || '';
    var receipts = (c.executor && Array.isArray(c.executor.receipt)) ? c.executor.receipt : [];
    var html = '<div class="attestation-card">';
    html += '<div class="att-header"><strong>Attested Computation (Read-Only)</strong>';
    if (c.runtime) html += '<span class="tag-pill">' + esc(c.runtime) + '</span>';
    html += '</div>';
    if (execRes || attRes || receipts.length > 0) {
      html += '<div class="att-meta">';
      if (execRes) html += '<span>Executor: ' + formatResourceRefHTML(execRes) + '</span>';
      if (attRes) html += '<span>Attester: ' + formatResourceRefHTML(attRes) + '</span>';
      if (receipts.length > 0) {
        html += '<span>Receipt: ' + receipts.map(function (r) { return '<code>' + esc(r) + '</code>'; }).join(', ') + '</span>';
      }
      html += '</div>';
    }
    if (Array.isArray(c.parameters) && c.parameters.length > 0) {
      html += '<div class="param-builder"><strong>Parameters (Preview Only)</strong>';
      c.parameters.forEach(function (p) {
        var req = p.required ? ' *' : '';
        html += '<div class="param-row">' +
          '<label>' + esc(p.name) + ' (' + esc(p.type) + ')' + req + '</label>' +
          '<input type="text" class="param-preview-input" data-prefix="' + esc(uidPrefix) + '" data-param="' + esc(p.name) + '" placeholder="' + esc(p.type) + '">' +
          '</div>';
      });
      html += '<div class="muted-note" id="' + esc(uidPrefix) + '-preview-out"></div></div>';
    }
    if (c.sanctionedQuery) {
      html += '<div class="computation-viewer"><strong>Read-only computation</strong><pre><code id="' + esc(uidPrefix) + '-query">' + esc(c.sanctionedQuery) + '</code></pre></div>';
    } else if (c.computationPath) {
      html += '<div class="computation-viewer"><strong>Read-only computation</strong><div class="muted-note">Computation file reference: <code>' + esc(c.computationPath) + '</code></div></div>';
    }
    html += '</div>';
    return html;
  }

  function wireParameterPreview(containerEl) {
    containerEl.querySelectorAll('.param-preview-input').forEach(function (inp) {
      inp.addEventListener('input', function () {
        var prefix = inp.getAttribute('data-prefix');
        var pairs = [];
        containerEl.querySelectorAll('.param-preview-input[data-prefix="' + prefix + '"]').forEach(function (other) {
          if (other.value) pairs.push('@' + other.getAttribute('data-param') + '=' + JSON.stringify(other.value));
        });
        var outEl = document.getElementById(prefix + '-preview-out');
        if (outEl) {
          outEl.textContent = pairs.length ? 'Preview binding: ' + pairs.join(', ') : '';
        }
      });
    });
  }

  function renderConceptDetail(raw) {
    var node = state.conceptsById[raw.id];
    var c = normalizeConcept(raw, node);
    state.activeConceptId = c.id;
    state.activeConceptDetail = c;
    state.conceptCache[c.id] = raw;
    rawReqSeq++;

    document.getElementById('exp-log-overlay').hidden = true;
    document.getElementById('exp-detail-empty').style.display = 'none';
    document.getElementById('exp-detail-content').hidden = false;
    document.getElementById('detail-raw-drawer').hidden = true;
    document.getElementById('graph-hint').style.display = 'none';

    var typeEl = document.getElementById('detail-type');
    typeEl.textContent = c.type || 'Concept';
    typeEl.style.background = global.OKFGraph.typeColor(c.type);
    document.getElementById('detail-id').textContent = c.id;
    document.getElementById('detail-title').textContent = c.title || c.id;
    document.getElementById('detail-description').textContent = c.description || '—';

    var resEl = document.getElementById('detail-resource');
    if (c.resource && /^https?:\/\//i.test(c.resource)) {
      resEl.innerHTML = '<a href="#" class="okf-link" data-okf-href="' + esc(c.resource) + '">' + esc(c.resource) + '</a>';
      bindMarkdownLinks(resEl, c.id);
    } else {
      resEl.textContent = c.resource || '—';
    }

    document.getElementById('detail-tags').innerHTML = c.tags.length
      ? c.tags.map(function (t) { return '<span class="tag-pill">' + esc(t) + '</span>'; }).join('')
      : '—';

    // Trust & Lifecycle Strip
    var trustParts = [];
    if (c.status) {
      trustParts.push('<span class="trust-badge status-' + esc(c.status) + '">' + esc(c.status) + '</span>');
    }
    if (c.supersededBy) {
      trustParts.push('<span class="trust-badge status-deprecated">Superseded by <button type="button" class="link-inline" id="superseded-link-btn">' + esc(c.supersededBy) + '</button></span>');
    }
    var verifiedTitle = '';
    if (c.verified.length > 0) {
      verifiedTitle = c.verified.map(function (v) {
        return (v.by || '') + (v.at ? ' @ ' + v.at : '');
      }).filter(Boolean).join('; ');
    }
    var tierSummary = c.trustTier;
    if (c.verified.length > 0 && c.verified[0].by) {
      tierSummary += ' (' + c.verified[0].by + (c.verified[0].at ? ' · ' + c.verified[0].at.slice(0, 10) : '') + ')';
    }
    trustParts.push('<span class="trust-badge tier-' + esc(c.trustTier) + '"' + (verifiedTitle ? ' title="' + esc(verifiedTitle) + '"' : '') + '>' + esc(tierSummary) + '</span>');

    if (c.staleAfter) {
      var parsedStale = Date.parse(c.staleAfter);
      if (isNaN(parsedStale)) {
        trustParts.push('<span class="trust-badge tier-unverified">stale_after: ' + esc(c.staleAfter) + '</span>');
      } else {
        var isStale = parsedStale <= Date.now();
        trustParts.push('<span class="trust-badge ' + (isStale ? 'freshness-stale' : 'freshness-ok') + '">' +
          (isStale ? 'Stale' : 'Fresh') + ' (stale_after: ' + esc(c.staleAfter) + ')</span>');
      }
    }
    var trustEl = document.getElementById('detail-trust');
    trustEl.innerHTML = trustParts.join('');
    var supBtn = document.getElementById('superseded-link-btn');
    if (supBtn) {
      supBtn.addEventListener('click', function () {
        if (/^https?:\/\//i.test(c.supersededBy)) {
          bridge.openLink(c.supersededBy)
            .then(function (res) {
              if (isResultError(res)) {
                showToast(extractText(res) || 'Host declined to open link.', true);
              }
            })
            .catch(function (err) { showToast(err.message, true); });
        } else {
          var target = resolveConceptId(stripHrefForConcept(c.supersededBy), c.id, state.conceptsById);
          if (target) inspectConcept(target);
          else showToast('Superseded target not found: ' + c.supersededBy, true);
        }
      });
    }

    var attEl = document.getElementById('detail-attestation');
    attEl.innerHTML = renderAttestationCardHTML(c, 'exp-att');
    wireParameterPreview(attEl);
    bindMarkdownLinks(attEl, c.id);

    var bodyEl = document.getElementById('detail-body');
    bodyEl.innerHTML = md.render(c.body, { idPrefix: 'exp-' });
    bindMarkdownLinks(bodyEl, c.id);

    // Backlinks
    renderActiveBacklinks(c.id);

    // Provenance sources
    var provSec = document.getElementById('detail-provenance');
    var provList = document.getElementById('provenance-list');
    if (c.sources.length > 0) {
      provSec.hidden = false;
      provList.innerHTML = c.sources.map(function (s, idx) {
        var res = s.resource || s.uri || '';
        var linkHtml = /^https?:\/\//i.test(res)
          ? '<a href="#" class="okf-link" data-okf-href="' + esc(res) + '">' + esc(s.title || res) + '</a>'
          : esc(s.title || res || ('Source ' + (idx + 1)));
        var metaParts = [];
        if (s.id) metaParts.push('ID: <code>' + esc(s.id) + '</code>');
        if (s.author) metaParts.push('Author: ' + esc(s.author));
        if (s.usage_count) metaParts.push('Usage: ' + esc(s.usage_count));
        var cardAttrs = s.id ? ' id="provenance-src-' + esc(s.id) + '" data-source-id="' + esc(s.id) + '"' : '';
        return '<div class="info-card"' + cardAttrs + '><div><strong>' + linkHtml + '</strong></div>' +
          (metaParts.length ? '<div class="muted-note">' + metaParts.join(' · ') + '</div>' : '') +
          '</div>';
      }).join('');
      bindMarkdownLinks(provList, c.id);
    } else {
      provSec.hidden = true;
    }

    // Legacy citations
    var citSec = document.getElementById('detail-citations');
    var citList = document.getElementById('citations-list');
    if (c.citations.length > 0) {
      citSec.hidden = false;
      citList.innerHTML = c.citations.map(function (cit) {
        var uri = cit.uri || '';
        var link = /^https?:\/\//i.test(uri)
          ? '<a href="#" class="okf-link" data-okf-href="' + esc(uri) + '">' + esc(cit.title || uri) + '</a>'
          : esc(cit.title || uri);
        return '<div class="info-card">[' + esc(cit.number) + '] ' + link + '</div>';
      }).join('');
      bindMarkdownLinks(citList, c.id);
    } else {
      citSec.hidden = true;
    }

    if (state.graph) state.graph.setActive(c.id);
    document.querySelectorAll('#exp-nav-tree .nav-item').forEach(function (el) {
      el.classList.toggle('active', el.getAttribute('data-id') === c.id);
    });
  }

  function inspectConcept(id) {
    if (!id) return;
    var reqId = ++conceptReqSeq;
    setPending(true, 'Loading ' + id + '...');
    bridge.callTool('get_concept', { id: id })
      .then(function (res) {
        setPending(false);
        if (reqId !== conceptReqSeq) return;
        if (isResultError(res)) {
          showToast(extractText(res) || ('Failed to load concept: ' + id), true);
          return;
        }
        var data = extractStructured(res);
        if (data && data.id) {
          data._rawMarkdown = extractText(res);
          renderConceptDetail(data);
        }
      })
      .catch(function (err) {
        setPending(false);
        if (reqId !== conceptReqSeq) return;
        showToast(err.message, true);
      });
  }

  function loadBundleGraph() {
    setPending(true, 'Refreshing graph...');
    if (!bridge.hasCapability('serverResources')) {
      setPending(false);
      showToast('This MCP host does not support the graph resource.', true);
      return Promise.resolve();
    }
    return bridge.readResource('okf://graph.json')
      .then(function (res) {
        if (!res || !Array.isArray(res.contents) || !res.contents[0] || !res.contents[0].text) {
          throw new Error('Empty graph resource payload');
        }
        var parsed = JSON.parse(res.contents[0].text);
        setPending(false);
        hydrateGraphPayload(parsed);
      }).catch(function (err) {
        setPending(false);
        showToast(err.message, true);
      });
  }

  function handleToolInput(params) {
    var args = (params && params.arguments) || {};
    state.lastToolInputArgs = args;
    if (args.query === undefined && args.type === undefined &&
        args.tag === undefined && args.exclude_deprecated === undefined) return;

    if (args.query !== undefined) document.getElementById('exp-search').value = args.query;
    if (args.type !== undefined) document.getElementById('exp-filter-type').value = args.type;
    if (args.tag !== undefined) document.getElementById('exp-filter-tag').value = args.tag;
    if (args.exclude_deprecated !== undefined) {
      document.getElementById('exp-exclude-deprecated').checked = Boolean(args.exclude_deprecated);
    }
    state.searchMatchIds = null;
    applyExplorerFilters();
  }

  function handleToolResult(result) {
    if (streamPendingActive) {
      streamPendingActive = false;
      setPending(false);
    }
    if (!result) return;
    if (isResultError(result)) {
      showToast(extractText(result) || 'Tool returned an error', true);
      return;
    }
    var data = extractStructured(result);
    if (!data) return;

    if (Array.isArray(data.concepts)) {
      if (Object.keys(state.conceptsById).length === 0) {
        hydrateGraphPayload({ title: state.bundleTitle, nodes: data.concepts, edges: [], types: [], tags: [] });
      } else if (data.concepts.length < Object.keys(state.conceptsById).length ||
        (state.lastToolInputArgs && (state.lastToolInputArgs.query || state.lastToolInputArgs.type || state.lastToolInputArgs.tag))) {
        var matchSet = {};
        data.concepts.forEach(function (c) {
          if (c && c.id) matchSet[c.id] = true;
        });
        state.searchMatchIds = matchSet;
        applyExplorerFilters();
      } else {
        state.searchMatchIds = null;
        applyExplorerFilters();
      }
      if (data.concepts.length > 0 && !state.activeConceptId) {
        inspectConcept(data.concepts[0].id);
      }
    } else if (data.frontmatter && data.id) {
      data._rawMarkdown = extractText(result);
      renderConceptDetail(data);
    }
  }

  function resourceText(result, uri) {
    if (!result || !Array.isArray(result.contents) || !result.contents[0] ||
        typeof result.contents[0].text !== 'string') {
      throw new Error('Empty resource response for ' + uri);
    }
    return result.contents[0].text;
  }

  function renderLiveGraphSchema(schema) {
    var nodes = Array.isArray(schema.nodes) ? schema.nodes : [];
    var relationships = Array.isArray(schema.relationships) ? schema.relationships : [];
    var nodeHTML = nodes.map(function (node) {
      return '<div class="schema-node-card"><strong>:' + esc(node.label) + '</strong>' +
        '<span>' + esc(node.count) + (Number(node.count) === 1 ? ' node' : ' nodes') + '</span></div>';
    }).join('');
    var relationshipHTML = relationships.map(function (relationship) {
      var count = Number(relationship.count) || 0;
      return '<div class="schema-relationship-card">' +
        '<span class="schema-endpoint">(:' + esc(relationship.from) + ')</span>' +
        '<span class="schema-relationship-name">-[:' + esc(relationship.type) + ']-&gt;</span>' +
        '<span class="schema-endpoint">(:' + esc(relationship.to) + ')</span>' +
        '<span class="schema-relationship-count">' + esc(count) +
        (count === 1 ? ' relationship' : ' relationships') + '</span></div>';
    }).join('');
    return '<div><h3>Node labels</h3><div class="schema-node-list">' +
      (nodeHTML || '<p class="muted-note">No nodes in this graph.</p>') +
      '</div></div><div><h3>Relationships</h3><div class="schema-relationship-list">' +
      (relationshipHTML || '<p class="muted-note">No relationships in this graph.</p>') +
      '</div></div>';
  }

  function stripDocumentFrontmatter(markdown) {
    if (markdown.indexOf('---') !== 0) return markdown;
    var end = markdown.indexOf('\n---\n', 3);
    return end === -1 ? markdown : markdown.slice(end + 5);
  }

  function loadHelpResources() {
    var liveContent = document.getElementById('help-live-content');
    var specContent = document.getElementById('help-spec-content');
    var computationsContent = document.getElementById('help-computations-content');
    liveContent.textContent = 'Loading live schema...';
    specContent.textContent = 'Loading graph specification...';
    computationsContent.textContent = 'Loading computations...';
    if (!bridge.hasCapability('serverResources')) {
      liveContent.textContent = 'This MCP host does not support server resources.';
      specContent.textContent = 'This MCP host does not support server resources.';
      computationsContent.textContent = 'This MCP host does not support server resources.';
      return;
    }

    setPending(true, 'Loading graph help...');
    var schemaRequest = bridge.readResource('okf://schema.json').then(function (result) {
      var schema = JSON.parse(resourceText(result, 'okf://schema.json'));
      liveContent.innerHTML = renderLiveGraphSchema(schema);
    }).catch(function (err) {
      liveContent.textContent = 'Could not load live graph schema: ' + err.message;
    });
    var specRequest = bridge.readResource('okf://graph-spec').then(function (result) {
      var specText = resourceText(result, 'okf://graph-spec');
      specContent.innerHTML = md.render(stripDocumentFrontmatter(specText), { idPrefix: 'help-spec-' });
      bindMarkdownLinks(specContent, '');
    }).catch(function (err) {
      specContent.textContent = 'Could not load graph specification: ' + err.message;
    });
    var computationsRequest = bridge.readResource('okf://computations').then(function (result) {
      var computationsText = resourceText(result, 'okf://computations');
      computationsContent.innerHTML = md.render(computationsText, { idPrefix: 'help-computations-' });
      bindMarkdownLinks(computationsContent, '');
    }).catch(function (err) {
      computationsContent.textContent = 'Could not load computations: ' + err.message;
    });
    Promise.all([schemaRequest, specRequest, computationsRequest]).then(function () {
      setPending(false);
    });
  }

  function selectHelpPage(page) {
    var pages = ['live', 'spec', 'computations'];
    pages.forEach(function (name) {
      var selected = name === page;
      document.getElementById('help-' + name + '-pane').hidden = !selected;
      document.getElementById('help-tab-' + name).classList.toggle('active', selected);
      document.getElementById('help-tab-' + name).setAttribute('aria-selected', selected ? 'true' : 'false');
    });
  }

  function bindUIEvents() {
    document.getElementById('refresh-btn').addEventListener('click', function () {
      state.conceptCache = {};
      state.searchMatchIds = null;
      loadBundleGraph().then(function () {
        if (state.activeConceptId) inspectConcept(state.activeConceptId);
      });
    });

    document.getElementById('help-btn').addEventListener('click', function () {
      var dialog = document.getElementById('help-dialog');
      if (!dialog.open) dialog.showModal();
      selectHelpPage('live');
      loadHelpResources();
    });
    document.getElementById('help-close').addEventListener('click', function () {
      document.getElementById('help-dialog').close();
    });
    document.getElementById('help-tab-live').addEventListener('click', function () {
      selectHelpPage('live');
    });
    document.getElementById('help-tab-spec').addEventListener('click', function () {
      selectHelpPage('spec');
    });
    document.getElementById('help-tab-computations').addEventListener('click', function () {
      selectHelpPage('computations');
    });

    document.getElementById('theme-btn').addEventListener('click', function () {
      if (bridge.clearHostThemeOverrides) bridge.clearHostThemeOverrides();
      var dark = !document.documentElement.classList.contains('dark');
      document.documentElement.classList.toggle('dark', dark);
      document.getElementById('sun-icon').hidden = !dark;
      document.getElementById('moon-icon').hidden = dark;
    });

    ['exp-search', 'exp-filter-type', 'exp-filter-tag', 'exp-filter-status', 'exp-filter-trust', 'exp-exclude-deprecated']
      .forEach(function (id) {
        var el = document.getElementById(id);
        el.addEventListener(id === 'exp-search' ? 'input' : 'change', function () {
          state.searchMatchIds = null;
          applyExplorerFilters();
        });
      });

    document.getElementById('exp-layout-select').addEventListener('change', function (e) {
      if (state.graph) state.graph.setLayout(e.target.value);
    });
    document.getElementById('exp-zoom-in').addEventListener('click', function () { if (state.graph) state.graph.zoomIn(); });
    document.getElementById('exp-zoom-out').addEventListener('click', function () { if (state.graph) state.graph.zoomOut(); });
    document.getElementById('exp-fit-btn').addEventListener('click', function () { if (state.graph) state.graph.fit(); });
    document.getElementById('exp-reset-btn').addEventListener('click', function () {
      document.getElementById('exp-search').value = '';
      document.getElementById('exp-filter-type').value = '';
      document.getElementById('exp-filter-tag').value = '';
      document.getElementById('exp-filter-status').value = '';
      document.getElementById('exp-filter-trust').value = '';
      document.getElementById('exp-exclude-deprecated').checked = false;
      state.searchMatchIds = null;
      state.activeConceptId = null;
      state.activeConceptDetail = null;
      rawReqSeq++;
      document.getElementById('exp-log-overlay').hidden = true;
      document.getElementById('exp-detail-content').hidden = true;
      document.getElementById('exp-detail-empty').style.display = 'flex';
      document.getElementById('graph-hint').style.display = '';
      if (state.graph) state.graph.setActive(null);
      applyExplorerFilters();
      if (state.graph) state.graph.fit();
    });

    document.getElementById('exp-log-btn').addEventListener('click', function () {
      document.getElementById('exp-detail-empty').style.display = 'none';
      document.getElementById('exp-detail-content').hidden = true;
      var ov = document.getElementById('exp-log-overlay');
      ov.hidden = false;
      var logBody = document.getElementById('exp-log-body');
      logBody.innerHTML = state.logMarkdown
        ? md.render(state.logMarkdown, { idPrefix: 'log-' })
        : '<p class="muted-note">No update log (log.md) in this bundle.</p>';
      bindMarkdownLinks(logBody, '');
    });

    document.getElementById('exp-close-log').addEventListener('click', function () {
      document.getElementById('exp-log-overlay').hidden = true;
      if (state.activeConceptDetail) {
        document.getElementById('exp-detail-content').hidden = false;
      } else {
        document.getElementById('exp-detail-empty').style.display = 'flex';
      }
    });

    document.getElementById('detail-pin-btn').addEventListener('click', function () {
      var c = state.activeConceptDetail;
      if (!c) return;
      var summary = 'Focused OKF concept: ' + c.id + ' (' + c.type + ', trust_tier=' + c.trustTier +
        (c.status ? ', status=' + c.status : '') + '). ' + c.description;
      bridge.updateModelContext(summary)
        .then(function (res) {
          handleHostActionResult(res, 'Pinned ' + c.id + ' to model context.', 'Host declined model context update.');
        })
        .catch(function (err) { showToast(err.message, true); });
    });

    document.getElementById('detail-ask-btn').addEventListener('click', function () {
      var c = state.activeConceptDetail;
      if (!c) return;
      bridge.sendMessage('Explain OKF concept `' + c.id + '` and its dependencies.')
        .then(function (res) {
          handleHostActionResult(res, 'Sent prompt to conversation.', 'Host declined to send message.');
        })
        .catch(function (err) { showToast(err.message, true); });
    });

    document.getElementById('detail-raw-btn').addEventListener('click', function () {
      var drawer = document.getElementById('detail-raw-drawer');
      if (!drawer.hidden) {
        rawReqSeq++;
        drawer.hidden = true;
        return;
      }
      if (!state.activeConceptId) return;
      var uri = 'okf://concept/' + state.activeConceptId;
      document.getElementById('detail-raw-uri').textContent = uri;
      var cachedRaw = state.activeConceptDetail && state.activeConceptDetail.rawMarkdown;
      if (!bridge.hasCapability('serverResources')) {
        if (cachedRaw) {
          document.getElementById('detail-raw-code').textContent = cachedRaw;
          drawer.hidden = false;
        } else {
          showToast('Raw markdown unavailable on this host.', true);
        }
        return;
      }
      var reqId = ++rawReqSeq;
      bridge.readResource(uri)
        .then(function (res) {
          if (reqId !== rawReqSeq) return;
          var txt = (res && res.contents && res.contents[0] && res.contents[0].text) || cachedRaw || '';
          document.getElementById('detail-raw-code').textContent = txt;
          drawer.hidden = false;
        })
        .catch(function (err) {
          if (reqId !== rawReqSeq) return;
          if (cachedRaw) {
            document.getElementById('detail-raw-code').textContent = cachedRaw;
            drawer.hidden = false;
          } else {
            showToast(err.message, true);
          }
        });
    });

    document.getElementById('detail-raw-copy').addEventListener('click', function () {
      copyText(document.getElementById('detail-raw-code').textContent);
    });

  }

  function copyText(txt) {
    if (!txt) return;
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(txt)
        .then(function () { showToast('Copied to clipboard.'); })
        .catch(function () { showToast('Clipboard unavailable in sandbox.', true); });
    } else {
      showToast('Clipboard unavailable in sandbox.', true);
    }
  }

  function init() {
    state.graph = global.OKFGraph.create(
      document.getElementById('graph-canvas'),
      document.getElementById('graph-tooltip'),
      {
        esc: esc,
        onSelect: function (id) { inspectConcept(id); },
      }
    );

    bindUIEvents();
    // Register all bridge handlers BEFORE calling connect()
    bridge.on('toolInput', handleToolInput);
    bridge.on('toolInputPartial', function () {
      if (!streamPendingActive) {
        streamPendingActive = true;
        setPending(true, 'Streaming tool input...');
      }
    });
    bridge.on('toolResult', handleToolResult);
    bridge.on('toolCancelled', function () {
      if (streamPendingActive) {
        streamPendingActive = false;
        setPending(false);
      }
      showToast('Tool execution cancelled.', true);
    });
    bridge.on('hostContextChanged', function () {
      var dark = document.documentElement.classList.contains('dark');
      document.getElementById('sun-icon').hidden = !dark;
      document.getElementById('moon-icon').hidden = dark;
    });

    bridge.connect().then(function () {
      applyCapabilityGating();
      var dark = document.documentElement.classList.contains('dark');
      document.getElementById('sun-icon').hidden = !dark;
      document.getElementById('moon-icon').hidden = dark;
      loadBundleGraph();
    }).catch(function (err) {
      showToast('Host bridge error: ' + err.message, true);
    });
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})(typeof window !== 'undefined' ? window : globalThis);
