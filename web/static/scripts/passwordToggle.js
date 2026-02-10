/**
 * Password Toggle Enhancement
 * Automatically adds show/hide toggle to all password inputs
 * Works with Bootstrap input groups
 */
document.addEventListener('DOMContentLoaded', () => {
    initPasswordToggles();
    
    // Handle dynamically added password fields
    const observer = new MutationObserver((mutations) => {
        mutations.forEach((mutation) => {
            if (mutation.addedNodes.length > 0) {
                initPasswordToggles();
            }
        });
    });
    
    observer.observe(document.body, {
        childList: true,
        subtree: true
    });
});

/**
 * Initialize password toggle buttons for all password inputs
 */
function initPasswordToggles() {
    // Find all password inputs that don't already have a toggle
    document.querySelectorAll('input[type="password"]:not([data-password-toggle-initialized])').forEach(input => {
        // Mark as initialized to avoid duplicate processing
        input.setAttribute('data-password-toggle-initialized', 'true');
        
        // Check if input is inside an input-group
        const inputGroup = input.closest('.input-group');
        
        if (inputGroup) {
            // Input is in an input-group - add button as last child of input-group
            const toggleBtn = createToggleBtn(input);
            inputGroup.appendChild(toggleBtn);
            
            // Adjust input padding to make room for button
            input.classList.add('pe-5');
        } else {
            // Input is standalone - wrap it in a position-relative container
            const wrapper = document.createElement('div');
            wrapper.className = 'password-toggle-wrapper position-relative';
            wrapper.style.width = '100%';
            
            input.parentNode.insertBefore(wrapper, input);
            wrapper.appendChild(input);
            
            const toggleBtn = createToggleBtn(input);
            wrapper.appendChild(toggleBtn);
        }
    });
}

/**
 * Create toggle button element
 */
function createToggleBtn(input) {
    const toggleBtn = document.createElement('button');
    toggleBtn.type = 'button';
    toggleBtn.className = 'password-toggle-btn btn btn-sm position-absolute end-0 top-50 translate-middle-y me-2 px-2 py-1';
    toggleBtn.setAttribute('aria-label', 'Toggle password visibility');
    toggleBtn.innerHTML = '<i class="bi bi-eye-slash"></i>';
    toggleBtn.title = 'Show password';
    
    // Add toggle functionality
    toggleBtn.addEventListener('click', (e) => {
        e.preventDefault();
        e.stopPropagation();
        
        const isPassword = input.type === 'password';
        input.type = isPassword ? 'text' : 'password';
        
        // Update icon and title
        const icon = toggleBtn.querySelector('i');
        if (isPassword) {
            icon.className = 'bi bi-eye';
            toggleBtn.title = 'Hide password';
            toggleBtn.setAttribute('aria-label', 'Hide password');
        } else {
            icon.className = 'bi bi-eye-slash';
            toggleBtn.title = 'Show password';
            toggleBtn.setAttribute('aria-label', 'Show password');
        }
        
        // Keep focus on the input
        input.focus();
    });
    
    // Keyboard support
    toggleBtn.addEventListener('keydown', (e) => {
        if (e.key === ' ' || e.key === 'Enter') {
            e.preventDefault();
            toggleBtn.click();
        }
    });
    
    return toggleBtn;
}