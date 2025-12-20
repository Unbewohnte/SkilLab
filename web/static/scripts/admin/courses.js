document.addEventListener("DOMContentLoaded", function() {
    // Global CSRF token
    window.csrfToken = document.querySelector('meta[name="csrf-token"]')?.content || '';
    
    // Initialize course management functionality
    initCourseManagement();
});

function initCourseManagement() {
    // Set up edit course buttons
    setupCourseEditButtons();
    
    // Set up delete course buttons
    setupCourseDeleteButtons();
    
    // Set up view details buttons
    setupCourseDetailsButtons();
    
    // Set up form submission
    setupCourseFormSubmission();
}

function setupCourseEditButtons() {
    document.querySelectorAll('.edit-course-btn').forEach(button => {
        button.addEventListener('click', function() {
            const courseId = this.getAttribute('data-course-id');
            const title = this.getAttribute('data-title');
            const isPublic = this.getAttribute('data-public') === 'true';
            
            // Set form values
            document.getElementById('editCourseId').value = courseId;
            document.getElementById('editCourseTitle').value = title;
            document.getElementById('editCoursePublic').checked = isPublic;
        });
    });
}

function setupCourseDeleteButtons() {
    document.querySelectorAll('.delete-course-btn').forEach(button => {
        button.addEventListener('click', function() {
            const courseTitle = this.getAttribute('data-title');
            const courseId = this.getAttribute('data-course-id');
            
            document.getElementById('deleteCourseTitle').textContent = courseTitle;
            document.getElementById('deleteCourseId').value = courseId;
        });
    });
}

function setupCourseDetailsButtons() {
    document.querySelectorAll('.view-course-details').forEach(button => {
        button.addEventListener('click', function() {
            const courseId = this.getAttribute('data-course-id');
            loadCourseDetails(courseId);
        });
    });
}

function loadCourseDetails(courseId) {
    const detailsBody = document.getElementById('courseDetailsBody');
    detailsBody.innerHTML = `
        <div class="text-center">
            <div class="spinner-border text-primary" role="status">
                <span class="visually-hidden">Loading...</span>
            </div>
        </div>
    `;
    
    fetch(`/admin/api/courses/${courseId}/details`, {
        headers: {
            'X-CSRF-Token': window.csrfToken
        }
    })
    .then(response => response.json())
    .then(course => {
        if (course) {
            detailsBody.innerHTML = `
                <h4>${course.title}</h4>
                <div class="mb-3">
                    <strong>{{call $.T "admin" "creator"}}:</strong> ${course.creatorName || 'Unknown'}
                </div>
                <div class="mb-3">
                    <strong>{{call $.T "admin" "description"}}:</strong>
                    <p>${course.summary || 'No description'}</p>
                </div>
                <div class="mb-3">
                    <strong>{{call $.T "admin" "parts_count"}}:</strong> ${course.partsCount || 0}
                </div>
                <div class="mb-3">
                    <strong>{{call $.T "admin" "enrollments"}}:</strong> ${course.enrollments || 0}
                </div>
                <div class="mb-3">
                    <strong>{{call $.T "admin" "status"}}:</strong>
                    <span class="badge bg-${course.public ? 'success' : 'secondary'}">
                        ${course.public ? '{{call $.T "admin" "public"}}' : '{{call $.T "admin" "private"}}'}
                    </span>
                </div>
                <div class="mb-3">
                    <strong>{{call $.T "admin" "created_at"}}:</strong> ${new Date(course.createdAt).toLocaleDateString()}
                </div>
                <div class="mb-3">
                    <strong>{{call $.T "admin" "tags"}}:</strong>
                    <div class="mt-2">
                        ${course.tags && course.tags.length > 0 ? 
                            course.tags.map(tag => `<span class="badge bg-primary me-1">${tag}</span>`).join('') :
                            '<span class="text-muted">{{call $.T "admin" "none"}}</span>'
                        }
                    </div>
                </div>
            `;
        } else {
            detailsBody.innerHTML = '<p class="text-danger">{{call $.T "admin" "course_details_not_found"}}</p>';
        }
    })
    .catch(error => {
        console.error('Error loading course details:', error);
        detailsBody.innerHTML = '<p class="text-danger">{{call $.T "admin" "failed_to_load_course_details"}}</p>';
    });
}

function setupCourseFormSubmission() {
    // Edit course form submission
    const editForm = document.getElementById('editCourseForm');
    if (editForm) {
        editForm.addEventListener('submit', function(e) {
            e.preventDefault();
            
            const courseId = document.getElementById('editCourseId').value;
            const formData = {
                title: document.getElementById('editCourseTitle').value,
                summary: document.getElementById('editCourseDescription').value,
                public: document.getElementById('editCoursePublic').checked
            };
            
            fetch(`/admin/api/courses/${courseId}/basic-info`, {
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
                    showAlert('success', '{{call $.T "admin" "course_updated_successfully"}}!');
                    setTimeout(() => location.reload(), 1500);
                } else {
                    throw new Error(data.error || '{{call $.T "admin" "unknown_error_occurred"}}');
                }
            })
            .catch(error => {
                console.error('Error:', error);
                showErrorAlert(error.message);
            });
        });
    }
    
    // Delete course confirmation
    const deleteBtn = document.getElementById('confirmDeleteCourse');
    if (deleteBtn) {
        deleteBtn.addEventListener('click', function() {
            const courseId = document.getElementById('deleteCourseId').value;
            
            fetch(`/admin/api/courses/${courseId}`, {
                method: 'DELETE',
                headers: {
                    'X-CSRF-Token': window.csrfToken
                }
            })
            .then(response => response.json())
            .then(data => {
                if (data.success) {
                    // Close modal
                    const modal = bootstrap.Modal.getInstance(document.getElementById('deleteCourseModal'));
                    if (modal) modal.hide();
                    
                    showAlert('success', '{{call $.T "admin" "course_deleted_successfully"}}!');
                    setTimeout(() => location.reload(), 1500);
                } else {
                    throw new Error(data.error || '{{call $.T "admin" "unknown_error_occurred"}}');
                }
            })
            .catch(error => {
                console.error('Error:', error);
                showErrorAlert(error.message);
            });
        });
    }
}

function showAlert(type, message) {
    const alertDiv = document.createElement('div');
    alertDiv.className = `alert alert-${type} alert-dismissible fade show position-fixed bottom-0 end-0 m-3`;
    alertDiv.style.zIndex = '2000';
    alertDiv.innerHTML = `
        <div class="d-flex align-items-center">
            <i class="bi bi-${type === 'success' ? 'check-circle-fill' : 'x-circle-fill'} me-2"></i>
            <div>${message}</div>
            <button type="button" class="btn-close ms-auto" data-bs-dismiss="alert" aria-label="Close"></button>
        </div>
    `;
    document.body.appendChild(alertDiv);
    setTimeout(() => {
        alertDiv.classList.remove('show');
        setTimeout(() => alertDiv.remove(), 300);
    }, 3000);
}

function showErrorAlert(message) {
    showAlert('danger', message);
}