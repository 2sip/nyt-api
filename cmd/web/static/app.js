// Copyright (C) 2026 2sip <https://github.com/2sip>
//
// This file is part of nyt-api.
//
// nyt-api is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// nyt-api is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with nyt-api. If not, see <https://www.gnu.org/licenses/>.

// State management
let currentAPIKey = '';
let currentKeySource = 'manual';
let activeFilters = [];
let currentTab = 'search';

// Check environment variable on page load
document.addEventListener('DOMContentLoaded', () => {
    checkEnvironmentVariable();
    setupEventListeners();
});

// Setup all event listeners
function setupEventListeners() {
    // Tab Switching
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.addEventListener('click', () => switchTab(btn.dataset.tab));
    });

    // Key source radio buttons
    document.querySelectorAll('input[name="key-source"]').forEach(radio => {
        radio.addEventListener('change', handleKeySourceChange);
    });

    // Toggle key visibility
    document.getElementById('toggle-key-visibility').addEventListener('click', toggleKeyVisibility);

    // File upload
    document.getElementById('key-file-input').addEventListener('change', handleFileUpload);

    // Search form
    document.getElementById('search-form').addEventListener('submit', handleSearch);

    // Top Stories form
    document.getElementById('topstories-form').addEventListener('submit', handleTopStories);

    // Most Popular form
    document.getElementById('mostpopular-form').addEventListener('submit', handleMostPopular);
    document.getElementById('mp-type').addEventListener('change', toggleShareType);

    // Times Wire form
    document.getElementById('timeswire-form').addEventListener('submit', handleTimesWire);

    // Books form
    document.getElementById('books-form').addEventListener('submit', handleBooks);
    document.getElementById('bk-action').addEventListener('change', toggleBooksInputs);

    // Archive form
    document.getElementById('archive-form').addEventListener('submit', handleArchive);

    // RSS form
    document.getElementById('rss-form').addEventListener('submit', handleRSS);

    // Filter Builder
    document.getElementById('add-filter-btn').addEventListener('click', handleAddFilter);
    document.getElementById('filter-value').addEventListener('keypress', (e) => {
        if (e.key === 'Enter') {
            e.preventDefault(); // Prevent form submit
            handleAddFilter();
        }
    });
}

// Check if environment variable is available
async function checkEnvironmentVariable() {
    try {
        const response = await fetch('/api/check-env');
        const data = await response.json();
        
        const envStatus = document.getElementById('env-status');
        if (data.available) {
            envStatus.textContent = '✅ Available';
            envStatus.style.color = '#1e8e3e';
        } else {
            envStatus.textContent = '❌ Not set';
            envStatus.style.color = '#d93025';
            // Disable the env option if not available
            document.getElementById('key-env').disabled = true;
            document.querySelector('label[for="key-env"]').style.opacity = '0.5';
        }
    } catch (error) {
        console.error('Failed to check environment variable:', error);
        document.getElementById('env-status').textContent = '❌ Error checking';
    }
}

// Handle key source change
function handleKeySourceChange(e) {
    currentKeySource = e.target.value;
    
    // Hide all input sections
    document.getElementById('manual-key-input').style.display = 'none';
    document.getElementById('file-key-input').style.display = 'none';
    document.getElementById('env-key-input').style.display = 'none';
    
    // Show selected input section
    if (currentKeySource === 'manual') {
        document.getElementById('manual-key-input').style.display = 'flex';
    } else if (currentKeySource === 'file') {
        document.getElementById('file-key-input').style.display = 'flex';
    } else if (currentKeySource === 'env') {
        document.getElementById('env-key-input').style.display = 'block';
    }
}

// Toggle API key visibility
function toggleKeyVisibility() {
    const keyInput = document.getElementById('api-key');
    const toggleBtn = document.getElementById('toggle-key-visibility');
    
    if (keyInput.type === 'password') {
        keyInput.type = 'text';
        toggleBtn.textContent = '🙈 Hide';
    } else {
        keyInput.type = 'password';
        toggleBtn.textContent = '👁️ Show';
    }
}

// Handle file upload
async function handleFileUpload(e) {
    const file = e.target.files[0];
    if (!file) return;
    
    const fileStatus = document.getElementById('file-status');
    fileStatus.textContent = 'Uploading...';
    fileStatus.className = 'file-status';
    
    const formData = new FormData();
    formData.append('keyfile', file);
    
    try {
        const response = await fetch('/api/upload-key', {
            method: 'POST',
            body: formData
        });
        
        const data = await response.json();
        
        if (response.ok) {
            currentAPIKey = data.apiKey;
            fileStatus.textContent = '✅ ' + data.message;
            fileStatus.className = 'file-status success';
        } else {
            fileStatus.textContent = '❌ ' + data.error;
            fileStatus.className = 'file-status error';
        }
    } catch (error) {
        fileStatus.textContent = '❌ Failed to upload file: ' + error.message;
        fileStatus.className = 'file-status error';
    }
}

// Handle search form submission
async function handleSearch(e) {
    e.preventDefault();
    
    // Get API key based on source
    let apiKey = '';
    let useEnv = false;
    
    if (currentKeySource === 'manual') {
        apiKey = document.getElementById('api-key').value.trim();
        if (!apiKey) {
            showError('Please enter your API key');
            return;
        }
    } else if (currentKeySource === 'file') {
        if (!currentAPIKey) {
            showError('Please upload a file containing your API key');
            return;
        }
        apiKey = currentAPIKey;
    } else if (currentKeySource === 'env') {
        useEnv = true;
    }
    
    // Get search parameters
    const query = document.getElementById('query').value.trim();
    if (!query) {
        showError('Please enter a search query');
        return;
    }
    
    const beginDate = document.getElementById('begin-date').value.replace(/-/g, '');
    const endDate = document.getElementById('end-date').value.replace(/-/g, '');
    const filterQuery = document.getElementById('filter-query').value.trim();
    const sort = document.getElementById('sort').value;
    const page = parseInt(document.getElementById('page').value);
    
    // Build request
    const searchRequest = {
        query,
        filterQuery,
        beginDate,
        endDate,
        sort,
        page,
        apiKey,
        useEnv
    };
    
    // Show loading
    showLoading();
    hideError();
    hideResults();
    
    try {
        const response = await fetch('/api/search', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(searchRequest)
        });
        
        const data = await response.json();
        console.log('API Response:', data); // Debugging
        
        if (response.ok) {
            displayResults(data);
        } else {
            showError(data.error || 'Search failed');
        }
    } catch (error) {
        showError('Network error: ' + error.message);
    } finally {
        hideLoading();
    }
}

// Display search results
function displayResults(data) {
    if (!data.response || !data.response.docs) {
        showError('No results found');
        return;
    }
    
    const resultsSection = document.getElementById('results-section');
    const resultsMeta = document.getElementById('results-meta');
    const resultsContainer = document.getElementById('results');
    
    // Show results section
    resultsSection.style.display = 'block';
    
    // Display metadata
    const totalHits = data.response.meta?.hits || 0;
    const offset = data.response.meta?.offset || 0;
    const responseTime = data.response.meta?.time || 0;
    
    resultsMeta.innerHTML = `
        <strong>${totalHits.toLocaleString()}</strong> articles found 
        (showing ${offset + 1}-${Math.min(offset + 10, totalHits)})
        • Response time: ${responseTime}ms
    `;
    
    // Display articles
    resultsContainer.innerHTML = '';
    
    if (data.response.docs.length === 0) {
        resultsContainer.innerHTML = '<p>No articles found. Try a different search query.</p>';
        return;
    }
    
    data.response.docs.forEach(article => {
        const articleEl = createArticleElement(article);
        resultsContainer.appendChild(articleEl);
    });
    
    // Update pagination
    updatePagination(totalHits, offset);
}

// Create article element
function createArticleElement(article) {
    const div = document.createElement('div');
    div.className = 'article';
    
    const headline = article.headline?.main || 'No headline';
    const url = article.web_url || '#';
    const snippet = article.snippet || 'No description available';
    const pubDate = article.pub_date ? new Date(article.pub_date).toLocaleDateString() : 'Unknown date';
    const section = article.section_name || 'General';
    const byline = article.byline?.original || 'Unknown author';
    
    let keywordsHTML = '';
    if (article.keywords && article.keywords.length > 0) {
        const keywords = article.keywords.slice(0, 5).map(kw => 
            `<span class="keyword">${kw.value}</span>`
        ).join('');
        keywordsHTML = `<div class="article-keywords">${keywords}</div>`;
    }
    
    div.innerHTML = `
        <h3 class="article-headline">
            <a href="${url}" target="_blank">${headline}</a>
        </h3>
        <div class="article-meta">
            <span>📅 ${pubDate}</span>
            <span>📰 ${section}</span>
            <span>✍️ ${byline}</span>
        </div>
        <p class="article-snippet">${snippet}</p>
        ${keywordsHTML}
    `;
    
    return div;
}

// Update pagination
function updatePagination(totalHits, currentOffset) {
    const paginationContainer = document.getElementById('pagination');
    const currentPage = Math.floor(currentOffset / 10);
    const totalPages = Math.min(Math.ceil(totalHits / 10), 100); // Max 100 pages
    
    paginationContainer.innerHTML = '';
    
    // Previous button
    const prevBtn = document.createElement('button');
    prevBtn.textContent = '← Previous';
    prevBtn.disabled = currentPage === 0;
    prevBtn.onclick = () => goToPage(currentPage - 1);
    paginationContainer.appendChild(prevBtn);
    
    // Page info
    const pageInfo = document.createElement('span');
    pageInfo.textContent = `Page ${currentPage + 1} of ${totalPages}`;
    pageInfo.style.padding = '10px 20px';
    paginationContainer.appendChild(pageInfo);
    
    // Next button
    const nextBtn = document.createElement('button');
    nextBtn.textContent = 'Next →';
    nextBtn.disabled = currentPage >= totalPages - 1;
    nextBtn.onclick = () => goToPage(currentPage + 1);
    paginationContainer.appendChild(nextBtn);
}

// Go to specific page
function goToPage(page) {
    document.getElementById('page').value = page;
    document.getElementById('search-form').dispatchEvent(new Event('submit'));
    window.scrollTo({ top: 0, behavior: 'smooth' });
}

// UI helper functions
function showLoading() {
    document.getElementById('loading').style.display = 'block';
}

function hideLoading() {
    document.getElementById('loading').style.display = 'none';
}

function showError(message) {
    const errorEl = document.getElementById('error');
    errorEl.textContent = '❌ ' + message;
    errorEl.style.display = 'block';
}

function hideError() {
    document.getElementById('error').style.display = 'none';
}

function hideResults() {
    document.getElementById('results-section').style.display = 'none';
}

// Filter Builder Functions

function handleAddFilter() {
    const fieldSelect = document.getElementById('filter-field');
    const valueInput = document.getElementById('filter-value');
    
    const field = fieldSelect.value;
    const label = fieldSelect.options[fieldSelect.selectedIndex].text;
    const value = valueInput.value.trim();
    
    if (!value) return;
    
    // Add to active filters
    activeFilters.push({ field, label, value });
    
    // Reset input
    valueInput.value = '';
    
    // Update UI
    renderFilters();
    updateFilterQuery();
}

function removeFilter(index) {
    activeFilters.splice(index, 1);
    renderFilters();
    updateFilterQuery();
}

function renderFilters() {
    const container = document.getElementById('active-filters');
    container.innerHTML = '';
    
    activeFilters.forEach((filter, index) => {
        const chip = document.createElement('div');
        chip.className = 'filter-chip';
        chip.innerHTML = `
            <span><strong>${filter.label}:</strong> ${filter.value}</span>
            <button type="button" onclick="removeFilter(${index})">×</button>
        `;
        container.appendChild(chip);
    });
}

function updateFilterQuery() {
    // Group values by field
    const groups = {};
    activeFilters.forEach(filter => {
        if (!groups[filter.field]) {
            groups[filter.field] = [];
        }
        groups[filter.field].push(`"${filter.value}"`);
    });
    
    // Construct Lucene query: field:("val1" "val2") AND ...
    const parts = [];
    for (const [field, values] of Object.entries(groups)) {
        parts.push(`${field}:(${values.join(' ')})`);
    }
    
    const fq = parts.join(' AND ');
    document.getElementById('filter-query').value = fq;
    console.log('Constructed FQ:', fq);
}

// Tab Management
function switchTab(tabId) {
    currentTab = tabId;
    
    // Update buttons
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.classList.toggle('active', btn.dataset.tab === tabId);
    });
    
    // Update content
    document.querySelectorAll('.tab-content').forEach(content => {
        content.classList.toggle('active', content.id === `tab-${tabId}`);
    });
}

// Handle Top Stories
async function handleTopStories(e) {
    e.preventDefault();
    
    const apiKey = await getEffectiveAPIKey();
    if (!apiKey) return;
    
    const section = document.getElementById('ts-section').value;
    
    // Show loading mechanism (reuse existing or create new specific container)
    // For simplicity, we'll reuse generic loading for now, but really each tab should have its own.
    // Let's assume global loading is fine for specific tab actions if we mask the area.
    showLoading(); 
    
    try {
        const response = await fetch('/api/topstories', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ section, apiKey, useEnv: currentKeySource === 'env' })
        });
        
        const data = await response.json();
        
        if (response.ok) {
            displayTopStories(data);
        } else {
            showError(data.error || 'Failed to fetch Top Stories');
        }
    } catch (error) {
        showError('Network error: ' + error.message);
    } finally {
        hideLoading();
    }
}

// Display Top Stories
function displayTopStories(data) {
    const container = document.getElementById('ts-results');
    container.innerHTML = '';
    
    if (data.num_results !== undefined) {
        const metaDiv = document.createElement('div');
        metaDiv.className = 'results-meta';
        metaDiv.style.marginBottom = '15px';
        metaDiv.innerHTML = `<strong>${data.num_results.toLocaleString()}</strong> stories found`;
        container.appendChild(metaDiv);
    }

    if (!data.results || data.results.length === 0) {
        container.innerHTML += '<p>No stories found.</p>';
        return;
    }
    
    data.results.forEach(story => {
        const div = document.createElement('div');
        div.className = 'article';
        
        const headline = story.title || 'No title';
        const url = story.url || '#';
        const abstract = story.abstract || '';
        const byline = story.byline || '';
        const published = new Date(story.created_date).toLocaleDateString();
        
        div.innerHTML = `
            <h3 class="article-headline">
                <a href="${url}" target="_blank">${headline}</a>
            </h3>
            <div class="article-meta">
                <span>📅 ${published}</span>
                <span>${story.section}</span>
                <span>${byline}</span>
            </div>
            <p class="article-snippet">${abstract}</p>
        `;
        container.appendChild(div);
    });
}

// Handle Most Popular
async function handleMostPopular(e) {
    e.preventDefault();
    
    const apiKey = await getEffectiveAPIKey();
    if (!apiKey) return;
    
    const type = document.getElementById('mp-type').value;
    const period = parseInt(document.getElementById('mp-period').value);
    const shareType = document.getElementById('mp-share-type').value;
    
    let endpoint = `/api/mostpopular/${type}`;
    const body = { period, apiKey, useEnv: currentKeySource === 'env' };
    
    if (type === 'shared') {
        body.shareType = shareType;
    }
    
    showLoading();
    
    try {
        const response = await fetch(endpoint, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(body)
        });
        
        const data = await response.json();
        
        if (response.ok) {
            displayMostPopular(data);
        } else {
            showError(data.error || 'Failed to fetch Most Popular articles');
        }
    } catch (error) {
        showError('Network error: ' + error.message);
    } finally {
        hideLoading();
    }
}

function toggleShareType() {
    const type = document.getElementById('mp-type').value;
    const shareGroup = document.getElementById('mp-share-type-group');
    shareGroup.style.display = type === 'shared' ? 'block' : 'none';
}

function displayMostPopular(data) {
    const container = document.getElementById('mp-results');
    container.innerHTML = '';

    if (data.num_results !== undefined) {
        const metaDiv = document.createElement('div');
        metaDiv.className = 'results-meta';
        metaDiv.style.marginBottom = '15px';
        metaDiv.innerHTML = `<strong>${data.num_results.toLocaleString()}</strong> articles found`;
        container.appendChild(metaDiv);
    }
    
    if (!data.results || data.results.length === 0) {
        container.innerHTML += '<p>No articles found.</p>';
        return;
    }
    
    data.results.forEach(article => {
        const div = document.createElement('div');
        div.className = 'article';
        
        const headline = article.title || 'No title';
        const url = article.url || '#';
        const abstract = article.abstract || '';
        const byline = article.byline || '';
        const published = article.published_date || 'Unknown date';
        const section = article.section || 'General';
        
        div.innerHTML = `
            <h3 class="article-headline">
                <a href="${url}" target="_blank">${headline}</a>
            </h3>
            <div class="article-meta">
                <span>📅 ${published}</span>
                <span>📰 ${section}</span>
                <span>✍️ ${byline}</span>
            </div>
            <p class="article-snippet">${abstract}</p>
        `;
        container.appendChild(div);
    });
}

// Handle Times Wire
async function handleTimesWire(e) {
    e.preventDefault();
    
    const apiKey = await getEffectiveAPIKey();
    if (!apiKey) return;
    
    const source = document.getElementById('tw-source').value;
    const section = document.getElementById('tw-section').value;
    const limit = parseInt(document.getElementById('tw-limit').value);
    
    showLoading();
    
    try {
        const response = await fetch('/api/timeswire/content', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ source, section, limit, apiKey, useEnv: currentKeySource === 'env' })
        });
        
        const data = await response.json();
        
        if (response.ok) {
            displayTimesWire(data);
        } else {
            showError(data.error || 'Failed to fetch Times Wire articles');
        }
    } catch (error) {
        showError('Network error: ' + error.message);
    } finally {
        hideLoading();
    }
}

function displayTimesWire(data) {
    const container = document.getElementById('tw-results');
    container.innerHTML = '';

    if (data.num_results !== undefined) {
        const metaDiv = document.createElement('div');
        metaDiv.className = 'results-meta';
        metaDiv.style.marginBottom = '15px';
        metaDiv.innerHTML = `<strong>${data.num_results.toLocaleString()}</strong> articles found`;
        container.appendChild(metaDiv);
    }
    
    if (!data.results || data.results.length === 0) {
        container.innerHTML += '<p>No articles found.</p>';
        return;
    }
    
    data.results.forEach(article => {
        const div = document.createElement('div');
        div.className = 'article';
        
        const headline = article.title || 'No title';
        const url = article.url || '#';
        const abstract = article.abstract || '';
        const byline = article.byline || '';
        const published = new Date(article.created_date).toLocaleString();
        const section = article.section || 'General';
        const source = article.source || '';
        
        div.innerHTML = `
            <h3 class="article-headline">
                <a href="${url}" target="_blank">${headline}</a>
            </h3>
            <div class="article-meta">
                <span>📅 ${published}</span>
                <span>📰 ${section}</span>
                <span>Sources: ${source}</span>
            </div>
            <p class="article-snippet">${abstract}</p>
        `;
        container.appendChild(div);
    });
}

// Handle Books
async function handleBooks(e) {
    e.preventDefault();
    
    const apiKey = await getEffectiveAPIKey();
    if (!apiKey) return;
    
    const action = document.getElementById('bk-action').value;
    const date = document.getElementById('bk-date').value || 'current';
    
    let endpoint = '/api/books/list';
    let body = { date, apiKey, useEnv: currentKeySource === 'env' };
    
    if (action === 'list') {
        const listName = document.getElementById('bk-list-name').value;
        if (!listName) {
            showError('Please enter a list name');
            return;
        }
        body.listName = listName;
    } else {
        endpoint = '/api/books/overview';
    }
    
    showLoading();
    
    try {
        const response = await fetch(endpoint, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(body)
        });
        
        const data = await response.json();
        
        if (response.ok) {
            displayBooks(data, action);
        } else {
            showError(data.error || 'Failed to fetch Books');
        }
    } catch (error) {
        showError('Network error: ' + error.message);
    } finally {
        hideLoading();
    }
}

function toggleBooksInputs() {
    const action = document.getElementById('bk-action').value;
    document.getElementById('bk-list-group').style.display = action === 'list' ? 'block' : 'none';
}

function displayBooks(data, action) {
    const container = document.getElementById('bk-results');
    container.innerHTML = '';
    
    if (action === 'list') {
        if (!data.results || !data.results.books) {
            container.innerHTML = '<p>No books found.</p>';
            return;
        }
        
        data.results.books.forEach(book => {
            const div = document.createElement('div');
            div.className = 'article'; // Reuse article style
            
            div.innerHTML = `
                <h3 class="article-headline">${book.title}</h3>
                <div class="article-meta">
                    <span>✍️ ${book.author}</span>
                    <span>📈 Rank: ${book.rank}</span>
                    <span>Weeks on list: ${book.weeks_on_list}</span>
                </div>
                <p class="article-snippet">${book.description}</p>
                ${book.book_image ? `<img src="${book.book_image}" style="max-height:150px; margin-top:10px;">` : ''}
            `;
            container.appendChild(div);
        });
    } else {
        // Overview
         if (!data.results || !data.results.lists) {
            container.innerHTML = '<p>No lists found.</p>';
            return;
        }
        
        data.results.lists.forEach(list => {
            const listDiv = document.createElement('div');
            listDiv.style.marginBottom = '20px';
            listDiv.innerHTML = `<h3>${list.list_name}</h3>`;
            
            list.books.forEach(book => {
                const div = document.createElement('div');
                div.className = 'article';
                div.style.marginLeft = '20px';
                
                div.innerHTML = `
                    <h4 class="article-headline">${book.title}</h4>
                    <div class="article-meta">
                        <span>✍️ ${book.author}</span>
                    </div>
                `;
                listDiv.appendChild(div);
            });
            container.appendChild(listDiv);
        });
    }
}

// Handle Archive
async function handleArchive(e) {
    e.preventDefault();
    
    const apiKey = await getEffectiveAPIKey();
    if (!apiKey) return;
    
    const year = parseInt(document.getElementById('ar-year').value);
    const month = parseInt(document.getElementById('ar-month').value);
    
    showLoading();
    
    try {
        const response = await fetch('/api/archive', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ year, month, apiKey, useEnv: currentKeySource === 'env' })
        });
        
        const data = await response.json();
        
        if (response.ok) {
            displayArchive(data);
        } else {
            showError(data.error || 'Failed to fetch Archive data');
        }
    } catch (error) {
        showError('Network error: ' + error.message);
    } finally {
        hideLoading();
    }
}

function displayArchive(data) {
    const container = document.getElementById('ar-results');
    container.innerHTML = '';
    
    if (!data.response || !data.response.docs || data.response.docs.length === 0) {
        container.innerHTML = '<p>No docs found in archive.</p>';
        return;
    }
    
    // Archive returns potentially thousands of items. Limiting display to 50.
    const docs = data.response.docs.slice(0, 50);
    const total = data.response.meta?.hits || data.response.docs.length;
    
    container.innerHTML = `<p>Showing first ${docs.length} of ${total} items</p>`;
    
    docs.forEach(doc => {
        const div = document.createElement('div');
        div.className = 'article';
        
        const headline = doc.headline?.main || 'No title';
        const url = doc.web_url || '#';
        const abstract = doc.snippet || doc.abstract || '';
        const published = doc.pub_date ? new Date(doc.pub_date).toLocaleDateString() : 'Unknown';
        
        div.innerHTML = `
            <h3 class="article-headline">
                <a href="${url}" target="_blank">${headline}</a>
            </h3>
            <div class="article-meta">
                <span>📅 ${published}</span>
                <span>${doc.section_name || ''}</span>
            </div>
            <p class="article-snippet">${abstract}</p>
        `;
        container.appendChild(div);
    });
}

// Handle RSS
async function handleRSS(e) {
    e.preventDefault();
    
    // RSS doesn't strictly need an API key for the public feeds, but we'll keep the flow consistent
    // or arguably, we just pass the section. My backend implementation `handleRSS` takes a section.
    
    const section = document.getElementById('rss-section').value;
    
    showLoading();
    
    try {
        const response = await fetch('/api/rss', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ section })
        });
        
        const data = await response.json();
        
        if (response.ok) {
            displayRSS(data);
        } else {
            showError(data.error || 'Failed to fetch RSS feed');
        }
    } catch (error) {
        showError('Network error: ' + error.message);
    } finally {
        hideLoading();
    }
}

function displayRSS(data) {
    const container = document.getElementById('rss-results');
    container.innerHTML = '';
    
    // The backend `GetRSSFeed` returns a map/struct that is basically valid JSON of the XML?
    // Let's check `api/rss.go` or the response structure.
    // The `xml2json` conversion might result in a structure like `rss.channel.item`.
    
    if (!data.rss || !data.rss.channel || !data.rss.channel.item) {
        container.innerHTML = '<p>No RSS items found.</p>';
        return;
    }
    
    const items = Array.isArray(data.rss.channel.item) ? data.rss.channel.item : [data.rss.channel.item];
    
    items.forEach(item => {
        const div = document.createElement('div');
        div.className = 'article';
        
        const title = item.title || 'No title';
        const link = item.link || '#';
        const description = item.description || '';
        const pubDate = item.pubDate ? new Date(item.pubDate).toLocaleString() : '';
        const creator = item['dc:creator'] || '';
        
        div.innerHTML = `
            <h3 class="article-headline">
                <a href="${link}" target="_blank">${title}</a>
            </h3>
            <div class="article-meta">
                <span>📅 ${pubDate}</span>
                <span>✍️ ${creator}</span>
            </div>
            <p class="article-snippet">${description}</p>
        `;
        container.appendChild(div);
    });
}

// Helper to get API key (replaces repeated logic)
async function getEffectiveAPIKey() {
    if (currentKeySource === 'manual') {
        const key = document.getElementById('api-key').value.trim();
        if (!key) {
            showError('Please enter your API key');
            return null;
        }
        return key;
    } else if (currentKeySource === 'file') {
        if (!currentAPIKey) {
            showError('Please upload a file containing your API key');
            return null;
        }
        return currentAPIKey;
    } else if (currentKeySource === 'env') {
        return 'env-placeholder'; // specific value not needed for frontend if useEnv is true
    }
    return null;
}
