// Global configuration
const API_BASE_URL = 'http://localhost:8080/api';

// Utility functions
function showAlert(message, type = 'info') {
    const alert = document.createElement('div');
    alert.className = `alert alert-${type}`;
    alert.innerHTML = `
        <i class="fas fa-${type === 'success' ? 'check-circle' : type === 'error' ? 'exclamation-circle' : 'info-circle'}"></i>
        ${message}
    `;
    
    // Add to page
    document.body.appendChild(alert);
    
    // Remove after 5 seconds
    setTimeout(() => {
        alert.remove();
    }, 5000);
}

// Check if user is logged in
function checkLogin() {
    const token = localStorage.getItem('token');
    const currentPage = window.location.pathname.split('/').pop();
    
    if (!token && currentPage !== 'login.html') {
        window.location.href = 'login.html';
        return false;
    }
    
    if (token && currentPage === 'login.html') {
        window.location.href = 'index.html';
        return false;
    }
    
    return !!token;
}

// API request helper
async function apiRequest(endpoint, options = {}) {
    const token = localStorage.getItem('token');
    const defaultHeaders = {
        'Content-Type': 'application/json',
    };
    
    if (token) {
        defaultHeaders['Authorization'] = `Bearer ${token}`;
    }
    
    try {
        const response = await fetch(`${API_BASE_URL}${endpoint}`, {
            headers: defaultHeaders,
            ...options
        });
        
        const data = await response.json();
        
        if (!response.ok) {
            throw new Error(data.message || 'Request failed');
        }
        
        return data;
    } catch (error) {
        console.error('API Request Error:', error);
        throw error;
    }
}

// Format currency
function formatCurrency(amount) {
    return new Intl.NumberFormat('id-ID', {
        style: 'currency',
        currency: 'IDR',
        minimumFractionDigits: 0
    }).format(amount);
}

// Format date
function formatDate(dateString) {
    const date = new Date(dateString);
    return date.toLocaleDateString('id-ID', {
        day: '2-digit',
        month: 'long',
        year: 'numeric'
    });
}

// Load user role to all pages
document.addEventListener('DOMContentLoaded', function() {
    const userRoleElements = document.querySelectorAll('#userRole');
    const role = localStorage.getItem('role') || 'User';
    
    userRoleElements.forEach(element => {
        element.textContent = role;
    });
    
    // Add logout functionality to all pages
    const logoutButtons = document.querySelectorAll('#logoutBtn');
    logoutButtons.forEach(button => {
        if (button) {
            button.addEventListener('click', function(e) {
                e.preventDefault();
                localStorage.removeItem('token');
                localStorage.removeItem('role');
                window.location.href = 'login.html';
            });
        }
    });
});

// Utility functions
function showAlert(message, type = 'info') {
    const alert = document.createElement('div');
    alert.className = `alert alert-${type}`;
    alert.innerHTML = `
        <i class="fas fa-${type === 'success' ? 'check-circle' : type === 'error' ? 'exclamation-circle' : 'info-circle'}"></i>
        ${message}
    `;
    
    document.body.appendChild(alert);
    
    setTimeout(() => {
        alert.remove();
    }, 5000);
}

// API request helper dengan error handling yang lebih baik
async function apiRequest(endpoint, options = {}) {
    const token = localStorage.getItem('token');
    const defaultHeaders = {
        'Content-Type': 'application/json',
    };
    
    if (token) {
        defaultHeaders['Authorization'] = `Bearer ${token}`;
    }
    
    try {
        const response = await fetch(`${API_BASE_URL}${endpoint}`, {
            headers: defaultHeaders,
            ...options
        });
        
        const data = await response.json();
        
        if (!response.ok) {
            // Coba ambil error message dari berbagai format response
            const errorMessage = data.message || data.error || data.status || 'Request failed';
            throw new Error(errorMessage);
        }
        
        return data;
    } catch (error) {
        console.error('API Request Error:', error);
        throw error;
    }
}

// Helper untuk load data dengan standard response format
async function loadData(endpoint) {
    try {
        const response = await apiRequest(endpoint);
        
        // Handle berbagai format response
        if (response.status === 'success' && response.data) {
            return response.data;
        } else if (Array.isArray(response.data)) {
            return response.data;
        } else if (Array.isArray(response)) {
            return response;
        } else {
            console.warn('Unexpected response format:', response);
            return [];
        }
    } catch (error) {
        showAlert(`Gagal memuat data: ${error.message}`, 'error');
        return [];
    }
}

// Export fungsi baru
window.loadData = loadData;

// Export functions for use in HTML files
window.checkLogin = checkLogin;
window.showAlert = showAlert;
window.formatCurrency = formatCurrency;
window.formatDate = formatDate;
window.apiRequest = apiRequest;