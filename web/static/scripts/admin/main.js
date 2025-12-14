document.addEventListener("DOMContentLoaded", function() {
    // Global admin functionality
    setupSidebarToggle();
    
    // Set up tab navigation
    setupTabNavigation();
    
    // Set up CSRF token for all fetch requests
    setupCSRFToken();
});

function setupSidebarToggle() {
    const sidebar = document.getElementById('adminSidebar');
    const sidebarOverlay = document.getElementById('sidebarOverlay');
    
    function toggleSidebar() {
        sidebar.classList.toggle('show');
        sidebarOverlay.classList.toggle('active');
        document.body.style.overflow = sidebar.classList.contains('show') ? 'hidden' : '';
    }
    
    // Event listeners for sidebar toggle
    document.querySelectorAll('.navbar-toggler, #sidebarOverlay').forEach(el => {
        if (el) {
            el.addEventListener('click', toggleSidebar);
        }
    });
    
    // Close sidebar when clicking a link
    if (sidebar) {
        sidebar.querySelectorAll('a').forEach(link => {
            link.addEventListener('click', function(e) {
                if (!this.hasAttribute('data-bs-toggle')) {
                    if (window.innerWidth < 768) {
                        toggleSidebar();
                    }
                }
            });
        });
    }
    
    // Close sidebar when resizing to desktop
    window.addEventListener('resize', function() {
        if (window.innerWidth >= 768) {
            sidebar?.classList.remove('show');
            sidebarOverlay?.classList.remove('active');
            document.body.style.overflow = '';
        }
    });
}

function setupTabNavigation() {
    // Handle tab activation
    document.querySelectorAll('.nav-link[data-bs-toggle="tab"]').forEach(tabLink => {
        tabLink.addEventListener('click', function() {
            // Update active state for sidebar
            document.querySelectorAll('.nav-link').forEach(el => el.classList.remove('active'));
            this.classList.add('active');
        });
    });
}

function setupCSRFToken() {
    // Store CSRF token for API requests
    const csrfToken = document.querySelector('meta[name="csrf-token"]')?.content;
    if (csrfToken) {
        window.csrfToken = csrfToken;
    }
}

// Helper function to fetch API data
function apiRequest(url, options = {}) {
    const defaultOptions = {
        headers: {
            'Content-Type': 'application/json',
            'X-CSRF-Token': window.csrfToken || ''
        }
    };
    
    return fetch(url, {
        ...defaultOptions,
        ...options
    });
}