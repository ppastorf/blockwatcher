// Simple component system for minimal boilerplate
console.log('JavaScript file loaded successfully!');

// Auto-redirect to add query parameter for cache-busting
if (
  window.location.href === 'http://localhost:8080/' ||
  window.location.href === 'http://localhost:8080'
) {
  console.log('Redirecting to add query parameter...');
  window.location.href = 'http://localhost:8080/?';
}

class Component {
  constructor(selector) {
    this.element = document.querySelector(selector);
    this.state = {};
  }

  setState(newState) {
    this.state = { ...this.state, ...newState };
    this.render();
  }

  render() {
    // Override in subclasses
  }
}

// API service
class APIService {
  constructor() {
    this.baseURL = '/api';
  }

  async request(endpoint, options = {}) {
    const url = `${this.baseURL}${endpoint}`;
    const config = {
      headers: {
        'Content-Type': 'application/json',
        ...options.headers,
      },
      ...options,
    };

    if (config.body && typeof config.body === 'object') {
      config.body = JSON.stringify(config.body);
    }

    try {
      const response = await fetch(url, config);

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const contentType = response.headers.get('content-type');
      if (contentType && contentType.includes('application/json')) {
        return await response.json();
      }

      return await response.text();
    } catch (error) {
      console.error('API request failed:', error);
      throw error;
    }
  }

  async getNodes() {
    return this.request('/nodes');
  }

  async getNode(id) {
    return this.request(`/nodes/${id}`);
  }

  async createNode(nodeData) {
    return this.request('/nodes', {
      method: 'POST',
      body: nodeData,
    });
  }

  async startNode(id) {
    return this.request(`/nodes/${id}/start`, {
      method: 'POST',
    });
  }

  async stopNode(id) {
    return this.request(`/nodes/${id}/stop`, {
      method: 'POST',
    });
  }

  async refreshNode(id) {
    return this.request(`/nodes/${id}/refresh`, {
      method: 'POST',
    });
  }

  async deleteNode(id) {
    return this.request(`/nodes/${id}`, {
      method: 'DELETE',
    });
  }
}

// WebSocket service for real-time updates
class WebSocketService {
  constructor() {
    this.ws = null;
    this.reconnectAttempts = 0;
    this.maxReconnectAttempts = 5;
    this.reconnectDelay = 1000;
    this.listeners = new Map();
  }

  connect() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const wsUrl = `${protocol}//${window.location.host}/ws`;

    this.ws = new WebSocket(wsUrl);

    this.ws.onopen = () => {
      console.log('WebSocket connected');
      this.reconnectAttempts = 0;
      this.emit('connection', { status: 'connected' });
    };

    this.ws.onmessage = event => {
      try {
        const data = JSON.parse(event.data);
        this.emit('message', data);
      } catch (error) {
        console.error('Failed to parse WebSocket message:', error);
      }
    };

    this.ws.onclose = () => {
      console.log('WebSocket disconnected');
      this.emit('connection', { status: 'disconnected' });
      this.reconnect();
    };

    this.ws.onerror = error => {
      console.error('WebSocket error:', error);
      this.emit('connection', { status: 'error' });
    };
  }

  reconnect() {
    if (this.reconnectAttempts < this.maxReconnectAttempts) {
      this.reconnectAttempts++;
      const delay =
        this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1);

      console.log(
        `Reconnecting in ${delay}ms... (attempt ${this.reconnectAttempts})`
      );

      setTimeout(() => {
        this.connect();
      }, delay);
    } else {
      console.error('Max reconnection attempts reached');
      this.emit('connection', { status: 'failed' });
    }
  }

  on(event, callback) {
    if (!this.listeners.has(event)) {
      this.listeners.set(event, []);
    }
    this.listeners.get(event).push(callback);
  }

  emit(event, data) {
    if (this.listeners.has(event)) {
      this.listeners.get(event).forEach(callback => callback(data));
    }
  }

  send(data) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(data));
    }
  }
}

// Node Monitor App
class NodeMonitorApp extends Component {
  constructor() {
    super('#app');
    this.api = new APIService();
    this.ws = new WebSocketService();
    this.nodes = [];
    this.filteredNodes = [];
    this.searchQuery = '';
    this.expandedRows = new Set(); // Track expanded rows
    this.refreshInterval = null; // Auto-refresh interval
    this.isRefreshing = false; // Track refresh state
    this.defaultRefreshInterval = 10000; // 10 seconds default
    this.init();
  }

  async init() {
    this.setupEventListeners();
    this.setupWebSocket();

    // Load nodes first, then start auto-refresh
    await this.loadNodes();

    // Start auto-refresh after initial load
    this.startAutoRefresh();
  }

  setupEventListeners() {
    // Add node button
    document.getElementById('add-node-btn').addEventListener('click', () => {
      this.showAddNodeModal();
    });

    // Refresh all button
    document.getElementById('refresh-all-btn').addEventListener('click', () => {
      this.refreshAllNodes();
    });

    // Add URL button
    document.getElementById('add-url-btn').addEventListener('click', () => {
      this.addUrlField();
    });

    // Search functionality
    document.getElementById('search-input').addEventListener('input', e => {
      this.handleSearch(e.target.value);
    });

    document
      .getElementById('clear-search-btn')
      .addEventListener('click', () => {
        this.clearSearch();
      });

    // Modal events
    const modal = document.getElementById('add-node-modal');
    const closeBtn = modal.querySelector('.close');
    const cancelBtn = document.getElementById('cancel-add');
    const form = document.getElementById('add-node-form');

    closeBtn.addEventListener('click', () => {
      this.hideAddNodeModal();
    });

    cancelBtn.addEventListener('click', () => {
      this.hideAddNodeModal();
    });

    form.addEventListener('submit', e => {
      e.preventDefault();
      this.handleAddNode();
    });

    // Close modal when clicking outside
    modal.addEventListener('click', e => {
      if (e.target === modal) {
        this.hideAddNodeModal();
      }
    });

    // Modal expand/collapse functionality
    const expandModalBtn = document.getElementById('expand-modal-btn');
    expandModalBtn.addEventListener('click', () => {
      this.toggleModalExpansion();
    });

    // Auto-refresh controls
    const refreshIntervalSelect = document.getElementById('refresh-interval');

    refreshIntervalSelect.addEventListener('change', e => {
      this.handleRefreshIntervalChange(parseInt(e.target.value));
    });
  }

  setupWebSocket() {
    this.ws.on('connection', data => {
      // Connection status removed from UI
    });

    this.ws.on('message', data => {
      if (data.type === 'initial_state') {
        // Only use WebSocket initial state if we don't have nodes loaded yet
        if (this.nodes.length === 0) {
          this.nodes = data.nodes;
          this.render();
        }
      } else if (data.type === 'update') {
        this.updateNodes(data.nodes);
      }
    });

    this.ws.connect();
  }

  async loadNodes() {
    try {
      console.log('Loading nodes from API...');
      this.nodes = await this.api.getNodes();
      console.log(`Loaded ${this.nodes.length} nodes:`, this.nodes);

      // Test if nodes have required properties
      this.nodes.forEach((node, index) => {
        console.log(`Node ${index}:`, {
          id: node.id,
          name: node.name,
          status: node.status,
          blockchain: node.blockchain,
          network: node.network,
          protocol: node.protocol,
          tags: node.tags,
          urls: node.urls,
        });
      });

      this.render();
    } catch (error) {
      console.error('Failed to load nodes:', error);
      this.showError('Failed to load nodes');
    }
  }

  showAddNodeModal() {
    document.getElementById('add-node-modal').style.display = 'block';
    document.getElementById('node-name').focus();
  }

  hideAddNodeModal() {
    document.getElementById('add-node-modal').style.display = 'none';
    document.getElementById('add-node-form').reset();
    // Clear URLs container
    document.getElementById('urls-container').innerHTML = '';
  }

  toggleModalExpansion() {
    const modal = document.getElementById('add-node-modal');
    const modalContent = modal.querySelector('.modal-content');
    const expandBtn = document.getElementById('expand-modal-btn');

    // Check if modal is currently expanded
    const isExpanded = modalContent.classList.contains('expanded');

    if (isExpanded) {
      // Collapse modal
      modalContent.classList.remove('expanded');
      expandBtn.textContent = '▼';
      expandBtn.title = 'Expand';
    } else {
      // Expand modal
      modalContent.classList.add('expanded');
      expandBtn.textContent = '▲';
      expandBtn.title = 'Collapse';
    }
  }

  // Auto-refresh functionality
  startAutoRefresh() {
    if (this.refreshInterval) {
      clearInterval(this.refreshInterval);
    }

    const interval = this.defaultRefreshInterval;
    if (interval > 0) {
      this.refreshInterval = setInterval(() => {
        this.refreshAllNodes();
      }, interval);

      this.isRefreshing = true;
      console.log(`Auto-refresh started with ${interval}ms interval`);
    }
  }

  stopAutoRefresh() {
    if (this.refreshInterval) {
      clearInterval(this.refreshInterval);
      this.refreshInterval = null;
    }

    this.isRefreshing = false;
    console.log('Auto-refresh stopped');
  }

  handleRefreshIntervalChange(newInterval) {
    this.defaultRefreshInterval = newInterval;

    if (newInterval > 0) {
      // Start or restart with new interval
      this.startAutoRefresh();
    } else {
      // Stop if interval is set to 0 (Never)
      this.stopAutoRefresh();
    }
  }

  addUrlField() {
    const container = document.getElementById('urls-container');
    const urlDiv = document.createElement('div');
    urlDiv.className = 'url-field';
    urlDiv.innerHTML = `
            <div style="display: flex; gap: 0.5rem; margin-bottom: 0.5rem; align-items: center;">
                <input type="text" placeholder="Link name" class="url-name" style="flex: 1; padding: 0.4rem; border: 1px solid #30363d; background: #0d1117; color: #c9d1d9; border-radius: 3px;">
                <select class="url-type" style="padding: 0.4rem; border: 1px solid #30363d; background: #0d1117; color: #c9d1d9; border-radius: 3px;">
                    <option value="dashboard">Dashboard</option>
                    <option value="runbook">Runbook</option>
                    <option value="docs">Docs</option>
                    <option value="logs">Logs</option>
                    <option value="metrics">Metrics</option>
                    <option value="other">Other</option>
                </select>
                <input type="url" placeholder="https://example.com" class="url-value" style="flex: 2; padding: 0.4rem; border: 1px solid #30363d; background: #0d1117; color: #c9d1d9; border-radius: 3px;">
                <button type="button" class="btn btn-danger btn-sm" onclick="this.parentElement.parentElement.remove()" title="Remove">×</button>
            </div>
        `;
    container.appendChild(urlDiv);
  }

  getUrlsFromForm() {
    const urlFields = document.querySelectorAll('.url-field');
    const urls = [];

    urlFields.forEach(field => {
      const nameInput = field.querySelector('.url-name');
      const typeSelect = field.querySelector('.url-type');
      const urlInput = field.querySelector('.url-value');

      if (nameInput.value.trim() && urlInput.value.trim()) {
        urls.push({
          name: nameInput.value.trim(),
          type: typeSelect.value,
          url: urlInput.value.trim(),
        });
      }
    });

    return urls;
  }

  renderNodeURLs(urls) {
    if (!urls || urls.length === 0) {
      return '<span style="color: #7d8590;">No links</span>';
    }

    return urls
      .map(
        url => `
            <a href="${url.url}" target="_blank" rel="noopener noreferrer" 
               class="url-link ${url.type}" 
               title="${url.name} (${url.type})">
                ${this.getUrlIcon(url.type)} ${url.name}
            </a>
        `
      )
      .join('');
  }

  renderNodeTags(tags) {
    if (!tags || tags.length === 0) {
      return '<span style="color: #7d8590;">No tags</span>';
    }

    return tags
      .map(tag => {
        const color = this.getTagColor(tag);
        return `<span class="node-tag" style="background: ${color.bg}; color: ${color.color}; border-color: ${color.border};">${tag}</span>`;
      })
      .join('');
  }

  getUrlIcon(type) {
    const icons = {
      dashboard: '',
      runbook: '',
      docs: '',
      logs: '',
      metrics: '',
      other: '',
    };
    return icons[type] || '';
  }

  toggleNodeExpansion(nodeId) {
    console.log('Toggling expansion for node:', nodeId);

    const detailsRow = document.getElementById(`details-${nodeId}`);
    const expandButton = document.getElementById(`expand-btn-${nodeId}`);

    console.log('Details row found:', !!detailsRow);
    console.log('Expand button found:', !!expandButton);

    if (!detailsRow || !expandButton) {
      console.error(
        'Could not find details row or expand button for node:',
        nodeId
      );
      console.log(
        'Available elements with details- prefix:',
        Array.from(document.querySelectorAll('[id^="details-"]')).map(
          el => el.id
        )
      );
      console.log(
        'Available elements with expand-btn- prefix:',
        Array.from(document.querySelectorAll('[id^="expand-btn-"]')).map(
          el => el.id
        )
      );
      return;
    }

    const currentDisplay = detailsRow.style.display;
    console.log('Current display style:', currentDisplay);

    if (currentDisplay === 'none' || currentDisplay === '') {
      detailsRow.style.display = 'table-row';
      expandButton.textContent = '▲';
      expandButton.title = 'Collapse';
      this.expandedRows.add(nodeId); // Track expanded row
      console.log('Expanded row');
    } else {
      detailsRow.style.display = 'none';
      expandButton.textContent = '▼';
      expandButton.title = 'Expand';
      this.expandedRows.delete(nodeId); // Remove from expanded rows
      console.log('Collapsed row');
    }
  }

  // Efficiently update nodes without full re-render
  updateNodes(newNodes) {
    // Store current expanded state before any updates
    const currentExpandedState = new Set();
    this.expandedRows.forEach(nodeId => {
      const detailsRow = document.getElementById(`details-${nodeId}`);
      if (detailsRow && detailsRow.style.display !== 'none') {
        currentExpandedState.add(nodeId);
      }
    });

    // Update the nodes array
    this.nodes = newNodes;

    // Update total count
    const totalNodesElement = document.getElementById('total-nodes');
    if (totalNodesElement) {
      totalNodesElement.textContent = this.nodes.length;
    }

    // Update each node row individually
    this.nodes.forEach(node => {
      this.updateNodeRow(node);
    });

    // Restore expanded state immediately after updates using requestAnimationFrame
    requestAnimationFrame(() => {
      currentExpandedState.forEach(nodeId => {
        const detailsRow = document.getElementById(`details-${nodeId}`);
        const expandButton = document.getElementById(`expand-btn-${nodeId}`);

        if (detailsRow && expandButton) {
          detailsRow.style.display = 'table-row';
          expandButton.textContent = '▲';
          expandButton.title = 'Collapse';
          this.expandedRows.add(nodeId);
        }
      });
    });
  }

  // Update a single node row
  updateNodeRow(node) {
    const row = document.querySelector(`tr[data-node-id="${node.id}"]`);
    if (!row) return;

    // Update status badge (now in cell index 1, after Actions)
    const statusCell = row.querySelector('.status-badge');
    if (statusCell) {
      statusCell.className = `status-badge ${this.getStatusClass(node.status)}`;
      statusCell.textContent = this.getStatusText(node.status);
    }

    // Update name and error (now in cell index 2)
    const nameCell = row.cells[2];
    if (nameCell) {
      nameCell.innerHTML = `
        <strong>${node.name}</strong>
        ${node.last_error ? `<br><small style="color: #f85149;">${node.last_error}</small>` : ''}
      `;
    }

    // Update latest block (now in cell index 6)
    const blockCell = row.cells[6];
    if (blockCell) {
      if (node.block_info) {
        blockCell.innerHTML = `
          <div class="block-number">#${node.block_info.number.toLocaleString()}</div>
          <small style="color: #7d8590;">${this.formatTimestamp(node.block_info.timestamp)}</small>
        `;
      } else {
        blockCell.textContent = 'N/A';
      }
    }

    // Update sync progress (now in cell index 7)
    const syncCell = row.cells[7];
    if (syncCell) {
      if (node.sync_status) {
        syncCell.innerHTML = `
          <div class="sync-progress">
            <div class="sync-progress-bar">
              <div class="sync-progress-fill" style="width: ${(node.sync_status.sync_progress * 100).toFixed(1)}%"></div>
            </div>
            <div class="sync-progress-text">
              ${node.sync_status.is_synced ? '' : `${(node.sync_status.sync_progress * 100).toFixed(0)}%`}
            </div>
          </div>
        `;
      } else {
        syncCell.textContent = 'N/A';
      }
    }

    // Update last check (now in cell index 8)
    const lastCheckCell = row.cells[8];
    if (lastCheckCell) {
      lastCheckCell.innerHTML = `<small style="color: #7d8590;">${this.formatTimestamp(node.last_check)}</small>`;
    }
  }

  // Restore expanded rows after re-rendering
  restoreExpandedRows() {
    this.expandedRows.forEach(nodeId => {
      const detailsRow = document.getElementById(`details-${nodeId}`);
      const expandButton = document.getElementById(`expand-btn-${nodeId}`);

      if (detailsRow && expandButton) {
        detailsRow.style.display = 'table-row';
        expandButton.textContent = '▲';
        expandButton.title = 'Collapse';
        this.expandedRows.add(nodeId);
      }
    });
  }

  // Generate consistent color for tag based on its name
  getTagColor(tagName) {
    // Predefined color palette for common tags
    const colorMap = {
      production: { bg: '#0d1117', color: '#3fb950', border: '#3fb950' },
      development: { bg: '#0d1117', color: '#d29922', border: '#d29922' },
      testing: { bg: '#0d1117', color: '#f85149', border: '#f85149' },
      local: { bg: '#0d1117', color: '#58a6ff', border: '#58a6ff' },
      external: { bg: '#0d1117', color: '#a5a5a5', border: '#a5a5a5' },
      secure: { bg: '#0d1117', color: '#3fb950', border: '#3fb950' },
      reliable: { bg: '#0d1117', color: '#3fb950', border: '#3fb950' },
      enterprise: { bg: '#0d1117', color: '#8b5cf6', border: '#8b5cf6' },
      ssl: { bg: '#0d1117', color: '#3fb950', border: '#3fb950' },
      websocket: { bg: '#0d1117', color: '#f59e0b', border: '#f59e0b' },
      realtime: { bg: '#0d1117', color: '#06b6d4', border: '#06b6d4' },
      mainnet: { bg: '#0d1117', color: '#10b981', border: '#10b981' },
      testnet: { bg: '#0d1117', color: '#f59e0b', border: '#f59e0b' },
      infura: { bg: '#0d1117', color: '#8b5cf6', border: '#8b5cf6' },
      geth: { bg: '#0d1117', color: '#06b6d4', border: '#06b6d4' },
      'bitcoin-core': { bg: '#0d1117', color: '#f7931a', border: '#f7931a' },
    };

    // Check if we have a predefined color for this tag
    if (colorMap[tagName.toLowerCase()]) {
      return colorMap[tagName.toLowerCase()];
    }

    // Generate consistent color based on tag name hash
    let hash = 0;
    for (let i = 0; i < tagName.length; i++) {
      const char = tagName.charCodeAt(i);
      hash = (hash << 5) - hash + char;
      hash = hash & hash; // Convert to 32-bit integer
    }

    // Use hash to select from predefined color palette
    const colors = [
      { bg: '#0d1117', color: '#58a6ff', border: '#58a6ff' }, // Blue
      { bg: '#0d1117', color: '#3fb950', border: '#3fb950' }, // Green
      { bg: '#0d1117', color: '#f85149', border: '#f85149' }, // Red
      { bg: '#0d1117', color: '#d29922', border: '#d29922' }, // Yellow
      { bg: '#0d1117', color: '#8b5cf6', border: '#8b5cf6' }, // Purple
      { bg: '#0d1117', color: '#06b6d4', border: '#06b6d4' }, // Cyan
      { bg: '#0d1117', color: '#f59e0b', border: '#f59e0b' }, // Orange
      { bg: '#0d1117', color: '#ec4899', border: '#ec4899' }, // Pink
      { bg: '#0d1117', color: '#10b981', border: '#10b981' }, // Emerald
      { bg: '#0d1117', color: '#6366f1', border: '#6366f1' }, // Indigo
    ];

    return colors[Math.abs(hash) % colors.length];
  }

  // Search functionality
  handleSearch(query) {
    this.searchQuery = query.toLowerCase().trim();

    if (this.searchQuery === '') {
      this.clearSearch();
      return;
    }

    // Filter nodes based on search query
    this.filteredNodes = this.nodes.filter(node => {
      // Search in node name
      if (node.name.toLowerCase().includes(this.searchQuery)) {
        return true;
      }

      // Search in network
      if (node.network.toLowerCase().includes(this.searchQuery)) {
        return true;
      }

      // Search in blockchain
      if (node.blockchain.toLowerCase().includes(this.searchQuery)) {
        return true;
      }

      // Search in tags
      if (
        node.tags &&
        node.tags.some(tag => tag.toLowerCase().includes(this.searchQuery))
      ) {
        return true;
      }

      return false;
    });

    // Show clear button
    document.getElementById('clear-search-btn').style.display = 'inline-block';

    // Update stats
    this.updateStats();

    // Re-render with filtered nodes
    this.renderFilteredNodes();
  }

  clearSearch() {
    this.searchQuery = '';
    this.filteredNodes = [];
    document.getElementById('search-input').value = '';
    document.getElementById('clear-search-btn').style.display = 'none';
    this.updateStats();
    this.render();
  }

  updateStats() {
    const totalNodesElement = document.getElementById('total-nodes');
    const filteredNodesElement = document.getElementById('filtered-nodes');
    const filteredCountElement = document.getElementById('filtered-count');

    if (totalNodesElement) {
      totalNodesElement.textContent = this.nodes.length;
    }

    if (this.searchQuery !== '') {
      if (filteredNodesElement && filteredCountElement) {
        filteredCountElement.textContent = this.filteredNodes.length;
        filteredNodesElement.style.display = 'inline';
      }
    } else {
      if (filteredNodesElement) {
        filteredNodesElement.style.display = 'none';
      }
    }
  }

  renderFilteredNodes() {
    const tbody = document.getElementById('nodes-tbody');

    if (this.filteredNodes.length === 0) {
      tbody.innerHTML = `
        <tr>
          <td colspan="9" style="text-align: center; padding: 2rem; color: #7d8590;">
            No nodes match your search "${this.searchQuery}"
          </td>
        </tr>
      `;
      return;
    }

    // Store current expanded state
    const currentExpandedState = new Set();
    this.expandedRows.forEach(nodeId => {
      const detailsRow = document.getElementById(`details-${nodeId}`);
      if (detailsRow && detailsRow.style.display !== 'none') {
        currentExpandedState.add(nodeId);
      }
    });

    // Render filtered nodes
    tbody.innerHTML = this.filteredNodes
      .map(node => this.renderNodeRow(node))
      .join('');

    // Restore expanded state
    requestAnimationFrame(() => {
      currentExpandedState.forEach(nodeId => {
        const detailsRow = document.getElementById(`details-${nodeId}`);
        const expandButton = document.getElementById(`expand-btn-${nodeId}`);

        if (detailsRow && expandButton) {
          detailsRow.style.display = 'table-row';
          expandButton.textContent = '▲';
          expandButton.title = 'Collapse';
          this.expandedRows.add(nodeId);
        }
      });
    });
  }

  renderNodeRow(node) {
    return `
      <tr data-node-id="${node.id}">
        <td>
          <button class="btn btn-primary" onclick="app.handleRefreshNode('${node.id}')" title="Refresh">
            ↻
          </button>
          <button class="btn btn-secondary" id="expand-btn-${node.id}" onclick="app.toggleNodeExpansion('${node.id}')" title="Expand/Collapse">
            ${(node.urls && node.urls.length > 0) || (node.tags && node.tags.length > 0) ? '▼' : ''}
          </button>
          ${
            !node.from_config
              ? `
          <button class="btn btn-danger" onclick="app.handleDeleteNode('${node.id}')" title="Remove">
            ×
          </button>
          `
              : `
          <button class="btn btn-disabled" disabled title="Cannot remove config nodes">
            ×
          </button>
          `
          }
        </td>
        <td>
          <span class="status-badge ${this.getStatusClass(node.status)}">
            ${this.getStatusText(node.status)}
          </span>
        </td>
        <td>
          <strong>${node.name}</strong>
          ${node.last_error ? `<br><small style="color: #f85149;">${node.last_error}</small>` : ''}
        </td>
        <td>${node.blockchain}</td>
        <td>${node.network}</td>
        <td>
          <span class="protocol-badge ${node.protocol}">${node.protocol.toUpperCase()}</span>
        </td>
        <td>
          ${
            node.block_info
              ? `
              <div class="block-number">#${node.block_info.number.toLocaleString()}</div>
              <small style="color: #7d8590;">${this.formatTimestamp(node.block_info.timestamp)}</small>
          `
              : 'N/A'
          }
        </td>
        <td>
          ${
            node.sync_status
              ? `
              <div class="sync-progress">
                <div class="sync-progress-bar">
                  <div class="sync-progress-fill" style="width: ${(node.sync_status.sync_progress * 100).toFixed(1)}%"></div>
                </div>
                <div class="sync-progress-text">
                  ${node.sync_status.is_synced ? '' : `${(node.sync_status.sync_progress * 100).toFixed(0)}%`}
                </div>
              </div>
          `
              : 'N/A'
          }
        </td>
        <td>
          <small style="color: #7d8590;">${this.formatTimestamp(node.last_check)}</small>
        </td>
      </tr>
      ${
        (node.urls && node.urls.length > 0) ||
        (node.tags && node.tags.length > 0)
          ? `
      <tr class="node-details-row" id="details-${node.id}" style="display: none;">
        <td colspan="9" class="node-details-cell" style="padding: 0;">
          <div class="node-details-content">
            ${
              node.tags && node.tags.length > 0
                ? `
            <div class="node-section">
              <h4>Tags</h4>
              <div class="node-tags-container">
                ${this.renderNodeTags(node.tags)}
              </div>
            </div>
            `
                : ''
            }
            ${
              node.urls && node.urls.length > 0
                ? `
            <div class="node-section">
              <h4>External Links</h4>
              <div class="node-urls-container">
                ${this.renderNodeURLs(node.urls)}
              </div>
            </div>
            `
                : ''
            }
          </div>
        </td>
      </tr>
      `
          : ''
      }
    `;
  }

  async handleAddNode() {
    const tagsInput = document.getElementById('node-tags').value;
    const tags = tagsInput
      ? tagsInput
          .split(',')
          .map(tag => tag.trim())
          .filter(tag => tag.length > 0)
      : [];

    // Extract protocol from RPC URL
    const rpcUrl = document.getElementById('node-rpc').value;
    let protocol = '';
    try {
      const urlObj = new URL(rpcUrl);
      protocol = urlObj.protocol.replace(':', '').toLowerCase();
    } catch (error) {
      this.showError('Invalid RPC URL format');
      return;
    }

    const formData = {
      name: document.getElementById('node-name').value,
      blockchain: document.getElementById('node-blockchain').value,
      network: document.getElementById('node-network').value,
      protocol: protocol,
      rpc_url: rpcUrl,
      tags: tags,
      urls: this.getUrlsFromForm(),
    };

    try {
      await this.api.createNode(formData);
      this.hideAddNodeModal();
      this.loadNodes();
    } catch (error) {
      console.error('Failed to add node:', error);
      this.showError('Failed to add node');
    }
  }

  async refreshAllNodes() {
    try {
      // Only refresh if we have nodes
      if (this.nodes.length === 0) {
        return;
      }

      // Refresh all nodes
      for (const node of this.nodes) {
        await this.api.refreshNode(node.id);
      }

      // Reload nodes to get updated data
      await this.loadNodes();

      console.log(`Refreshed ${this.nodes.length} nodes`);
    } catch (error) {
      console.error('Failed to refresh nodes:', error);
      // Don't show error for auto-refresh to avoid spam
      if (!this.isRefreshing) {
        this.showError('Failed to refresh nodes');
      }
    }
  }

  async handleRefreshNode(nodeId) {
    try {
      await this.api.refreshNode(nodeId);
      this.loadNodes();
    } catch (error) {
      console.error('Failed to refresh node:', error);
      this.showError('Failed to refresh node');
    }
  }

  async handleDeleteNode(nodeId) {
    if (confirm('Are you sure you want to delete this node?')) {
      try {
        await this.api.deleteNode(nodeId);
        this.loadNodes();
      } catch (error) {
        console.error('Failed to delete node:', error);
        this.showError('Failed to delete node');
      }
    }
  }

  getStatusClass(status) {
    return status.toLowerCase();
  }

  getStatusText(status) {
    return status.charAt(0).toUpperCase() + status.slice(1);
  }

  formatTimestamp(timestamp) {
    if (!timestamp) return 'N/A';

    const date = new Date(timestamp);
    const now = new Date();
    const diff = now - date;

    // If less than 1 minute, show "just now"
    if (diff < 60000) return 'Just now';

    // If less than 1 hour, show minutes
    if (diff < 3600000) {
      const minutes = Math.floor(diff / 60000);
      return `${minutes}m ago`;
    }

    // If less than 24 hours, show hours
    if (diff < 86400000) {
      const hours = Math.floor(diff / 3600000);
      return `${hours}h ago`;
    }

    // Otherwise show date
    return date.toLocaleDateString() + ' ' + date.toLocaleTimeString();
  }

  formatUptime(startTime) {
    if (!startTime) return 'N/A';

    const start = new Date(startTime);
    const now = new Date();
    const diff = now - start;

    const seconds = Math.floor(diff / 1000);
    const minutes = Math.floor(seconds / 60);
    const hours = Math.floor(minutes / 60);
    const days = Math.floor(hours / 24);

    if (days > 0) return `${days}d ${hours % 24}h`;
    if (hours > 0) return `${hours}h ${minutes % 60}m`;
    if (minutes > 0) return `${minutes}m ${seconds % 60}s`;
    return `${seconds}s`;
  }

  render() {
    const tbody = document.getElementById('nodes-tbody');
    console.log('Rendering nodes:', this.nodes.length, 'nodes');
    console.log('Table body element:', tbody);

    if (!tbody) {
      console.error('Table body element not found!');
      return;
    }

    // Update stats
    this.updateStats();

    if (this.nodes.length === 0) {
      console.log('No nodes to render, showing empty state');
      tbody.innerHTML = `
        <tr>
          <td colspan="9" style="text-align: center; padding: 2rem; color: #7d8590;">
            No nodes monitored
          </td>
        </tr>
      `;
      return;
    }

    // If there's an active search, render filtered nodes
    if (this.searchQuery !== '') {
      console.log('Rendering filtered nodes');
      this.renderFilteredNodes();
      return;
    }

    // Render all nodes
    console.log('Rendering all nodes');
    try {
      const nodeRows = this.nodes.map(node => {
        try {
          return this.renderNodeRow(node);
        } catch (error) {
          console.error('Error rendering node row for', node.id, ':', error);
          return `<tr><td colspan="9">Error rendering node: ${node.id}</td></tr>`;
        }
      });
      tbody.innerHTML = nodeRows.join('');
    } catch (error) {
      console.error('Error rendering nodes:', error);
      tbody.innerHTML = '<tr><td colspan="9">Error rendering nodes</td></tr>';
    }

    // Restore expanded rows after re-rendering
    requestAnimationFrame(() => this.restoreExpandedRows());
  }

  showError(message) {
    // Simple error notification - could be enhanced with a proper notification system
    alert(message);
  }
}

// Initialize the app when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
  console.log('DOM loaded, initializing app...');
  window.app = new NodeMonitorApp();
  console.log('App initialized:', window.app);
});
