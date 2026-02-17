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

// Check environment variable on page load
document.addEventListener('DOMContentLoaded', () => {
    checkEnvironmentVariable();
    setupEventListeners();
});

// Setup all event listeners
function setupEventListeners() {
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
    const totalHits = data.response.metadata?.hits || 0;
    const offset = data.response.metadata?.offset || 0;
    const responseTime = data.response.metadata?.time || 0;
    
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
