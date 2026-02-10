document.addEventListener('DOMContentLoaded', () => {
    // Toast containers
    const toastContainer = document.getElementById('toastContainer');
    
    let toastTimeout = null;
    let currentToast = null;
    
    // Default durations
    const DURATIONS = {
        success: 3000,
        error: 5000,
        warning: 4000,
        info: 4000
    };
    
    // Toast types configuration
    const TOAST_TYPES = {
        success: {
            icon: 'bi-check-circle-fill',
            color: 'success',
            duration: DURATIONS.success
        },
        error: {
            icon: 'bi-exclamation-circle-fill',
            color: 'danger',
            duration: DURATIONS.error
        },
        warning: {
            icon: 'bi-exclamation-triangle-fill',
            color: 'warning',
            duration: DURATIONS.warning
        },
        info: {
            icon: 'bi-info-circle-fill',
            color: 'info',
            duration: DURATIONS.info
        }
    };
    
    /**
     * Show a toast notification
     * @param {string} type - Type of toast: 'success', 'error', 'warning', 'info'
     * @param {string} message - The message to display
     * @param {string} [title] - Optional title for the toast
     * @param {number} [duration] - Optional duration before auto-dismiss (in ms)
     */
    function showToast(type, message, title, duration) {
        // Clear any existing timeout
        if (toastTimeout) {
            clearTimeout(toastTimeout);
        }
        
        // Remove existing toast if any
        if (currentToast) {
            currentToast.remove();
        }
        
        // Get type configuration
        const config = TOAST_TYPES[type] || TOAST_TYPES.info;
        
        // Use default title if not provided
        if (!title) {
            title = type.charAt(0).toUpperCase() + type.slice(1);
        }
        
        // Use default duration if not provided
        if (!duration) {
            duration = config.duration;
        }
        
        // Create toast element
        const toast = document.createElement('div');
        toast.className = `toast-notification toast-${config.color} show`;
        
        toast.innerHTML = `
            <div class="toast-content">
                <div class="toast-icon">
                    <i class="bi ${config.icon}"></i>
                </div>
                <div class="toast-body">
                    <h5 class="toast-title">${title}</h5>
                    <p class="toast-message">${message}</p>
                </div>
                <button class="toast-close" aria-label="Close">
                    <i class="bi bi-x-lg"></i>
                </button>
            </div>
            <div class="toast-progress"></div>
        `;
        
        // Add to container
        toastContainer.appendChild(toast);
        currentToast = toast;
        
        // Close button handler
        const closeButton = toast.querySelector('.toast-close');
        closeButton.addEventListener('click', () => {
            hideToast(toast);
        });
        
        // Click anywhere on toast to dismiss
        toast.addEventListener('click', (e) => {
            if (e.target === toast || e.target.closest('.toast-content')) {
                hideToast(toast);
            }
        });
        
        // Prevent clicks inside content from closing
        toast.querySelector('.toast-content').addEventListener('click', (e) => {
            e.stopPropagation();
        });
        
        // Set up auto-dismiss
        toastTimeout = setTimeout(() => {
            hideToast(toast);
        }, duration);
        
        // Start progress animation
        const progressBar = toast.querySelector('.toast-progress');
        progressBar.style.animation = `progress-bar ${duration}ms linear forwards`;
    }
    
    /**
     * Hide a toast notification
     * @param {HTMLElement} toast - The toast element to hide
     */
    function hideToast(toast) {
        if (toastTimeout) {
            clearTimeout(toastTimeout);
            toastTimeout = null;
        }
        
        toast.classList.remove('show');
        
        // Remove after animation completes
        setTimeout(() => {
            if (toast.parentNode) {
                toast.parentNode.removeChild(toast);
            }
            currentToast = null;
        }, 300);
    }
    
    // Public methods
    window.showSuccess = (message, title, duration) => {
        showToast('success', message, title, duration);
    };
    
    window.showError = (message, title, duration) => {
        showToast('error', message, title, duration);
    };
    
    window.showWarning = (message, title, duration) => {
        showToast('warning', message, title, duration);
    };
    
    window.showInfo = (message, title, duration) => {
        showToast('info', message, title, duration);
    };
    
    // Add global error handler for uncaught exceptions
    window.addEventListener('error', (event) => {
        showError(
            `Unexpected error: ${event.message}`,
            'Application Error',
            10000
        );
    });
    
    // Add global unhandled promise rejection handler
    window.addEventListener('unhandledrejection', (event) => {
        const message = event.reason?.message || 'Unknown error';
        showError(
            `Unhandled promise rejection: ${message}`,
            'Promise Error',
            10000
        );
        event.preventDefault();
    });
});