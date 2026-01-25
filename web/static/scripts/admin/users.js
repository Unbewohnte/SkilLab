document.addEventListener("DOMContentLoaded", function() {
    // Global CSRF token
    window.csrfToken = document.querySelector('meta[name="csrf-token"]')?.content || '';
    
    // Initialize user management functionality
    initUserManagement();
});

function initUserManagement() {
    try {
        // Set up edit and delete buttons
        setupUserEditButtons();
        setupUserDeleteButtons();
        
        // Set up form submission
        setupUserFormSubmission();
    } catch (error) {
        console.error('Error initializing user management:', error);
    }
}

function setupUserEditButtons() {
    document.querySelectorAll('.edit-user-btn').forEach(button => {
        button.addEventListener('click', function() {
            const userId = this.getAttribute('data-user-id');
            const userEmail = this.getAttribute('data-user-email');
            const userUsername = this.getAttribute('data-user-username');
            const isActive = this.getAttribute('data-user-is-active') === 'true';
            const isPremium = this.getAttribute('data-user-is-premium') === 'true';
            const isVerified = this.getAttribute('data-user-is-verified') === 'true';
            const roleIds = (this.getAttribute('data-user-roles') || '').split(',').filter(id => id);
            
            // Set form values
            document.getElementById('editUserId').value = userId;
            document.getElementById('editUserEmail').value = userEmail;
            
            // Set username display (if available)
            const usernameDisplay = document.getElementById('editUserUsernameDisplay');
            if (usernameDisplay) {
                if (userUsername) {
                    usernameDisplay.textContent = userUsername;
                    usernameDisplay.classList.remove('text-muted');
                } else {
                    usernameDisplay.textContent = '{{call $.T "admin" "not_set"}}';
                    usernameDisplay.classList.add('text-muted');
                }
            }
            
            document.getElementById('editUserActive').checked = isActive;
            document.getElementById('editUserPremium').checked = isPremium;
            document.getElementById('editUserVerified').checked = isVerified;
            
            // Set roles
            const roleSelect = document.getElementById('editUserRoles');
            if (roleSelect) {
                Array.from(roleSelect.options).forEach(option => {
                    option.selected = roleIds.includes(option.value);
                });
            }
        });
    });
}

function setupUserDeleteButtons() {
    document.querySelectorAll('.delete-user-btn').forEach(button => {
        button.addEventListener('click', function() {
            const userEmail = this.getAttribute('data-user-email');
            const userUsername = this.getAttribute('data-user-username');
            const userId = this.getAttribute('data-user-id');
            
            const displayName = userUsername || userEmail;
            document.getElementById('deleteUserEmail').textContent = displayName;
            document.getElementById('deleteUserId').value = userId;
        });
    });
}

function setupUserFormSubmission() {
    // Edit user form submission
    const editForm = document.getElementById('editUserForm');
    if (editForm) {
        editForm.addEventListener('submit', function(e) {
            e.preventDefault();
            
            const userId = document.getElementById('editUserId').value;
            const roleSelect = document.getElementById('editUserRoles');
            const selectedRoles = roleSelect ? 
                Array.from(roleSelect.selectedOptions).map(opt => opt.value) : [];
            
            const formData = {
                email: document.getElementById('editUserEmail').value,
                is_active: document.getElementById('editUserActive').checked,
                is_premium: document.getElementById('editUserPremium').checked,
                is_verified: document.getElementById('editUserVerified').checked,
                roles: selectedRoles
            };
            
            // Get display name for success message
            const usernameDisplay = document.getElementById('editUserUsernameDisplay');
            const displayName = usernameDisplay?.textContent || document.getElementById('editUserEmail').value;
            
            fetch(`/admin/api/users/${userId}`, {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                    'X-CSRF-Token': window.csrfToken
                },
                body: JSON.stringify(formData)
            })
            .then(response => response.json())
            .then(data => {
                if (data.success) {
                    // Show success message
                    const alertDiv = document.createElement('div');
                    alertDiv.className = 'alert alert-success alert-dismissible fade show position-fixed bottom-0 end-0 m-3';
                    alertDiv.style.zIndex = '2000';
                    alertDiv.innerHTML = `
                        <div class="d-flex align-items-center">
                            <i class="bi bi-check-circle-fill me-2"></i>
                            <div>{{call $.T "admin" "user_updated_success"}}: ${displayName}</div>
                            <button type="button" class="btn-close ms-auto" data-bs-dismiss="alert" aria-label="Close"></button>
                        </div>
                    `;
                    document.body.appendChild(alertDiv);
                    
                    // Remove alert after 3 seconds
                    setTimeout(() => {
                        alertDiv.remove();
                    }, 3000);
                    
                    // Reload the users table after a delay
                    setTimeout(() => {
                        location.reload();
                    }, 1500);
                } else {
                    throw new Error(data.error || '{{call $.T "admin" "update_failed"}}');
                }
            })
            .catch(error => {
                console.error('Error:', error);
                // Show error message
                const alertDiv = document.createElement('div');
                alertDiv.className = 'alert alert-danger alert-dismissible fade show position-fixed bottom-0 end-0 m-3';
                alertDiv.style.zIndex = '2000';
                alertDiv.innerHTML = `
                    <div class="d-flex align-items-center">
                        <i class="bi bi-x-circle-fill me-2"></i>
                        <div>${error.message}</div>
                        <button type="button" class="btn-close ms-auto" data-bs-dismiss="alert" aria-label="Close"></button>
                    </div>
                `;
                document.body.appendChild(alertDiv);
                setTimeout(() => {
                    alertDiv.remove();
                }, 5000);
            });
        });
    }
    
    // Delete user confirmation
    const deleteBtn = document.getElementById('confirmDeleteUser');
    if (deleteBtn) {
        deleteBtn.addEventListener('click', function() {
            const userId = document.getElementById('deleteUserId').value;
            const displayName = document.getElementById('deleteUserEmail').textContent;
            
            fetch(`/admin/api/users/${userId}`, {
                method: 'DELETE',
                headers: {
                    'X-CSRF-Token': window.csrfToken
                }
            })
            .then(response => response.json())
            .then(data => {
                if (data.success) {
                    // Close modal
                    const modal = bootstrap.Modal.getInstance(document.getElementById('deleteUserModal'));
                    modal.hide();
                    
                    // Show success message
                    const alertDiv = document.createElement('div');
                    alertDiv.className = 'alert alert-success alert-dismissible fade show position-fixed bottom-0 end-0 m-3';
                    alertDiv.style.zIndex = '2000';
                    alertDiv.innerHTML = `
                        <div class="d-flex align-items-center">
                            <i class="bi bi-check-circle-fill me-2"></i>
                            <div>${{call $.T "admin" "user_deleted_success"}}: ${displayName}</div>
                            <button type="button" class="btn-close ms-auto" data-bs-dismiss="alert" aria-label="Close"></button>
                        </div>
                    `;
                    document.body.appendChild(alertDiv);
                    
                    // Remove alert after 3 seconds
                    setTimeout(() => {
                        alertDiv.remove();
                    }, 3000);
                    
                    // Reload the users table after a delay
                    setTimeout(() => {
                        location.reload();
                    }, 1500);
                } else {
                    throw new Error(data.error || '{{call $.T "admin" "deletion_failed"}}');
                }
            })
            .catch(error => {
                console.error('Error:', error);
                // Show error message
                const alertDiv = document.createElement('div');
                alertDiv.className = 'alert alert-danger alert-dismissible fade show position-fixed bottom-0 end-0 m-3';
                alertDiv.style.zIndex = '2000';
                alertDiv.innerHTML = `
                    <div class="d-flex align-items-center">
                        <i class="bi bi-x-circle-fill me-2"></i>
                        <div>${error.message}</div>
                        <button type="button" class="btn-close ms-auto" data-bs-dismiss="alert" aria-label="Close"></button>
                    </div>
                `;
                document.body.appendChild(alertDiv);
                setTimeout(() => {
                    alertDiv.remove();
                }, 5000);
            });
        });
    }
}