document.addEventListener("DOMContentLoaded", function() {
    // Content management functionality
    setupContentManagement();
});

function setupContentManagement() {
    // Edit content button handlers
    document.querySelectorAll('.edit-content-btn').forEach(button => {
        button.addEventListener('click', function() {
            const contentId = this.getAttribute('data-content-id');
            document.getElementById('editContentId').value = contentId;
            document.getElementById('editContentTitle').value = this.getAttribute('data-title');
            document.getElementById('editContentType').value = this.getAttribute('data-type');
            document.getElementById('editContentActive').checked = this.getAttribute('data-is-active') === 'true';
        });
    });
    
    // Delete content button handlers
    document.querySelectorAll('.delete-content-btn').forEach(button => {
        button.addEventListener('click', function() {
            const contentId = this.getAttribute('data-content-id');
            const title = this.getAttribute('data-title');
            document.getElementById('deleteContentId').value = contentId;
            document.getElementById('deleteContentTitle').textContent = title;
        });
    });
    
    // Form submission handlers
    document.getElementById('editContentForm')?.addEventListener('submit', function(e) {
        e.preventDefault();
        const contentId = document.getElementById('editContentId').value;
        const formData = {
            title: document.getElementById('editContentTitle').value,
            type: document.getElementById('editContentType').value,
            content: document.getElementById('editContentBody').value,
            is_active: document.getElementById('editContentActive').checked
        };
        
        apiRequest(`/admin/api/content/${contentId}`, {
            method: 'PUT',
            body: JSON.stringify(formData)
        })
        .then(response => response.json())
        .then(data => {
            if (data.success) {
                location.reload();
            } else {
                alert('Error updating content: ' + (data.error || 'Unknown error'));
            }
        })
        .catch(error => {
            console.error('Error:', error);
            alert('Failed to update content');
        });
    });
    
    document.getElementById('confirmDeleteContent')?.addEventListener('click', function() {
        const contentId = document.getElementById('deleteContentId').value;
        
        apiRequest(`/admin/api/content/${contentId}`, {
            method: 'DELETE'
        })
        .then(response => response.json())
        .then(data => {
            if (data.success) {
                location.reload();
            } else {
                alert('Error deleting content: ' + (data.error || 'Unknown error'));
            }
        })
        .catch(error => {
            console.error('Error:', error);
            alert('Failed to delete content');
        });
    });
}