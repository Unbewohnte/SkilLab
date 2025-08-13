document.addEventListener('DOMContentLoaded', () => {
    const errorToast = document.getElementById('errorToast');
    const toastTitle = errorToast.querySelector('.error-toast-title');
    const toastMessage = errorToast.querySelector('.error-toast-message');
    const toastClose = errorToast.querySelector('.error-toast-close');
    const toastProgress = errorToast.querySelector('.error-toast-progress');
    
    let toastTimeout = null;
    let progressAnimation = null;
    
    // Default duration for auto-dismiss (in milliseconds)
    const DEFAULT_DURATION = 5000;
    
    /**
     * Show an error toast notification
     * @param {string} message - The error message to display
     * @param {string} [title='Error'] - Optional title for the error
     * @param {number} [duration=5000] - Optional duration before auto-dismiss (in ms)
     */
    window.showError = function(message, title = 'Error', duration = DEFAULT_DURATION) {
        // Clear any existing timeout
        if (toastTimeout) {
            clearTimeout(toastTimeout);
        }
        
        // Clear any existing progress animation
        if (progressAnimation) {
            toastProgress.style.animation = 'none';
            setTimeout(() => {
                toastProgress.style.animation = '';
            }, 10);
        }
        
        // Update content
        toastTitle.textContent = title;
        toastMessage.textContent = message;
        
        // Show the toast
        errorToast.classList.add('show');
        
        // Set up auto-dismiss
        toastTimeout = setTimeout(() => {
            hideError();
        }, duration);
        
        // Start progress animation
        toastProgress.style.animation = `progress-bar ${duration}ms linear forwards`;
    };
    
    /**
     * Hide the error toast notification
     */
    window.hideError = function() {
        // Clear any existing timeout
        if (toastTimeout) {
            clearTimeout(toastTimeout);
            toastTimeout = null;
        }
        
        // Hide the toast
        errorToast.classList.remove('show');
        
        // Reset progress bar
        toastProgress.style.animation = 'none';
        setTimeout(() => {
            toastProgress.style.animation = '';
        }, 10);
    };
    
    // Close button click handler
    toastClose.addEventListener('click', (e) => {
        e.preventDefault();
        hideError();
    });
    
    // Allow clicking anywhere on the toast to dismiss it
    errorToast.addEventListener('click', (e) => {
        if (e.target === errorToast || e.target.closest('.error-toast-content')) {
            hideError();
        }
    });
    
    // Prevent click events inside the toast from closing it
    errorToast.querySelector('.error-toast-content').addEventListener('click', (e) => {
        e.stopPropagation();
    });
    
    // Add global error handler for uncaught exceptions
    window.addEventListener('error', (event) => {
        showError(
            `Unexpected error: ${event.message}\nFile: ${event.filename}\nLine: ${event.lineno}`,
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