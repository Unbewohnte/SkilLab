document.addEventListener("DOMContentLoaded", function() {
    // Initialize user management functionality
    initUserManagement();
});

function initUserManagement() {
    // Prepare users data for JavaScript
    const usersDataElement = document.getElementById('usersData');
    if (!usersDataElement) return;
    
    try {
        const usersData = JSON.parse(usersDataElement.textContent || '[]');
        window.usersData = usersData;
        
        // Set up edit and delete buttons
        setupUserEditButtons(usersData);
        setupUserDeleteButtons(usersData);
        
        // Set up form submission
        setupUserFormSubmission();
    } catch (error) {
        console.error('Error initializing user management:', error);
    }
}

function setupUserEditButtons(usersData) {
    document.querySelectorAll('.edit-user-btn').forEach(button => {
        button.addEventListener('click', function() {
            const userId = this.getAttribute('data-user-id');
            const user = usersData.find(u => u.ID === userId);
            
            if (user) {
                document.getElementById('editUserId').value = user.ID;
                document.getElementById('editUserEmail').value = user.Email;
                document.getElementById('editUserActive').checked = user.IsActive;
                document.getElementById('editUserPremium').checked = user.IsPremium;
                document.getElementById('editUserVerified').checked = user.IsVerified;
                
                if (user.LastLogin) {
                    const lastLoginDate = new Date(user.LastLogin);
                    document.getElementById('editUserLastLogin').value = lastLoginDate.toISOString().slice(0, 16);
                }
                
                // Set roles
                const roleSelect = document.getElementById('editUserRoles');
                if (roleSelect && user.Roles) {
                    Array.from(roleSelect.options).forEach(option => {
                        option.selected = user.Roles.some(r => r.ID === option.value);
                    });
                }
            }
        });
    });
}

function setupUserDeleteButtons(usersData) {
    document.querySelectorAll('.delete-user-btn').forEach(button => {
        button.addEventListener('click', function() {
            const userEmail = this.getAttribute('data-user-email');
            document.getElementById('deleteUserEmail').textContent = userEmail;
            document.getElementById('deleteUserId').value = this.getAttribute('data-user-id');
        });
    });
}

function setupUserFormSubmission() {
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
                roles: selectedRoles,
                last_login: document.getElementById('editUserLastLogin').value || null
            };
            
            apiRequest(`/admin/users/${userId}`, {
                method: 'PUT',
                body: JSON.stringify(formData)
            })
            .then(response => response.json())
            .then(data => {
                if (data.success) {
                    location.reload();
                } else {
                    alert('Error updating user: ' + (data.error || 'Unknown error'));
                }
            })
            .catch(error => {
                console.error('Error:', error);
                alert('Failed to update user: ' + error.message);
            });
        });
    }
    
    const deleteBtn = document.getElementById('confirmDeleteUser');
    if (deleteBtn) {
        deleteBtn.addEventListener('click', function() {
            const userId = document.getElementById('deleteUserId').value;
            
            apiRequest(`/admin/users/${userId}`, {
                method: 'DELETE'
            })
            .then(response => response.json())
            .then(data => {
                if (data.success) {
                    location.reload();
                } else {
                    alert('Error deleting user: ' + (data.error || 'Unknown error'));
                }
            })
            .catch(error => {
                console.error('Error:', error);
                alert('Failed to delete user: ' + error.message);
            });
        });
    }
}