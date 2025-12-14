document.addEventListener("DOMContentLoaded", function() {
    // Initialize user growth chart
    initUserGrowthChart();
    
    // Set up data table filtering
    setupDataTable();
});

function initUserGrowthChart() {
    const userGrowthCtx = document.getElementById("userGrowthChart")?.getContext("2d");
    if (!userGrowthCtx || typeof Chart === "undefined") return;
    
    // Get chart data from DOM or make an API call
    const chartData = {
        labels: window.dashboardData?.userGrowthLabels || [],
        datasets: [{
            label: "New Users",
            data: window.dashboardData?.userGrowthData || [],
            backgroundColor: "rgba(78, 115, 223, 0.05)",
            borderColor: "rgba(78, 115, 223, 1)",
            pointRadius: 3,
            pointBackgroundColor: "rgba(78, 115, 223, 1)",
            pointBorderColor: "rgba(78, 115, 223, 1)",
            tension: 0.3,
            fill: true,
        }]
    };
    
    new Chart(userGrowthCtx, {
        type: "line",
        data: chartData,
        options: {
            maintainAspectRatio: false,
            scales: {
                x: { grid: { display: false } },
                y: { beginAtZero: true },
            },
        },
    });
}

function setupDataTable() {
    const table = document.getElementById("dataTable");
    if (!table) return;
    
    const tbody = table.querySelector("tbody");
    if (!tbody) return;
    
    const rows = Array.from(tbody.querySelectorAll("tr"));
    
    // Add search input
    const searchRow = document.createElement("div");
    searchRow.className = "mb-3";
    searchRow.innerHTML = `
        <input type="text" id="tableSearch" class="form-control" placeholder="Search activities...">
    `;
    table.parentNode.insertBefore(searchRow, table);
    
    const searchInput = document.getElementById("tableSearch");
    
    // Add sort functionality to headers
    document.querySelectorAll("th[data-sort]").forEach((th, index) => {
        th.style.cursor = "pointer";
        th.classList.add("sortable");
        th.addEventListener("click", () => {
            const isAsc = th.dataset.sortDir !== "asc";
            th.dataset.sortDir = isAsc ? "asc" : "desc";
            
            const sortedRows = [...rows].sort((a, b) => {
                const aText = a.cells[index].textContent.trim();
                const bText = b.cells[index].textContent.trim();
                
                // Try numeric sort
                const aNum = parseFloat(aText);
                const bNum = parseFloat(bText);
                if (!isNaN(aNum) && !isNaN(bNum)) {
                    return isAsc ? aNum - bNum : bNum - aNum;
                }
                
                // Fallback to string sort
                return isAsc
                    ? aText.localeCompare(bText)
                    : bText.localeCompare(aText);
            });
            
            // Clear and re-append rows
            tbody.innerHTML = '';
            sortedRows.forEach(row => tbody.appendChild(row));
        });
    });
    
    // Live search filter
    searchInput?.addEventListener("input", (e) => {
        const query = e.target.value.toLowerCase().trim();
        rows.forEach(row => {
            const text = row.textContent.toLowerCase();
            row.style.display = text.includes(query) ? "" : "none";
        });
    });
}