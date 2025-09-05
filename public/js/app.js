// Aerie Control Panel JavaScript

// WebSocket connection for real-time updates
class AerieWebSocket {
    constructor() {
        this.ws = null;
        this.reconnectAttempts = 0;
        this.maxReconnectAttempts = 5;
        this.reconnectDelay = 1000;
    }

    connect() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/ws`;
        
        try {
            this.ws = new WebSocket(wsUrl);
            
            this.ws.onopen = () => {
                console.log('WebSocket connected');
                this.reconnectAttempts = 0;
            };
            
            this.ws.onmessage = (event) => {
                this.handleMessage(JSON.parse(event.data));
            };
            
            this.ws.onclose = () => {
                console.log('WebSocket disconnected');
                this.reconnect();
            };
            
            this.ws.onerror = (error) => {
                console.error('WebSocket error:', error);
            };
        } catch (error) {
            console.error('Failed to connect WebSocket:', error);
            this.reconnect();
        }
    }

    reconnect() {
        if (this.reconnectAttempts < this.maxReconnectAttempts) {
            this.reconnectAttempts++;
            console.log(`Attempting to reconnect... (${this.reconnectAttempts}/${this.maxReconnectAttempts})`);
            
            setTimeout(() => {
                this.connect();
            }, this.reconnectDelay * this.reconnectAttempts);
        }
    }

    handleMessage(data) {
        switch (data.type) {
            case 'system_stats':
                this.updateSystemStats(data.payload);
                break;
            case 'notification':
                this.showNotification(data.payload);
                break;
            default:
                console.log('Unknown message type:', data.type);
        }
    }

    updateSystemStats(stats) {
        // Update dashboard stats if on dashboard page
        const cpuElement = document.querySelector('[data-stat="cpu"]');
        const memoryElement = document.querySelector('[data-stat="memory"]');
        const diskElement = document.querySelector('[data-stat="disk"]');
        const connectionsElement = document.querySelector('[data-stat="connections"]');

        if (cpuElement) cpuElement.textContent = `${stats.cpu_usage.toFixed(1)}%`;
        if (memoryElement) memoryElement.textContent = `${stats.memory_usage.toFixed(1)}%`;
        if (diskElement) diskElement.textContent = `${stats.disk_usage.toFixed(1)}%`;
        if (connectionsElement) connectionsElement.textContent = stats.connections;
    }

    showNotification(notification) {
        // Create and show notification
        const notificationEl = document.createElement('div');
        notificationEl.className = `fixed top-4 right-4 p-4 rounded-md shadow-lg z-50 ${this.getNotificationClass(notification.level)}`;
        notificationEl.innerHTML = `
            <div class="flex">
                <div class="flex-1">
                    <p class="text-sm font-medium">${notification.title}</p>
                    <p class="text-sm">${notification.message}</p>
                </div>
                <button class="ml-4 text-sm underline" onclick="this.parentElement.parentElement.remove()">
                    Dismiss
                </button>
            </div>
        `;
        
        document.body.appendChild(notificationEl);
        
        // Auto-remove after 5 seconds
        setTimeout(() => {
            if (notificationEl.parentElement) {
                notificationEl.remove();
            }
        }, 5000);
    }

    getNotificationClass(level) {
        switch (level) {
            case 'success':
                return 'bg-green-100 text-green-800 border border-green-200';
            case 'warning':
                return 'bg-yellow-100 text-yellow-800 border border-yellow-200';
            case 'error':
                return 'bg-red-100 text-red-800 border border-red-200';
            default:
                return 'bg-blue-100 text-blue-800 border border-blue-200';
        }
    }

    send(data) {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify(data));
        }
    }
}

// Initialize WebSocket connection
const aerieWS = new AerieWebSocket();

// Initialize when DOM is loaded
document.addEventListener('DOMContentLoaded', function() {
    // Connect WebSocket
    aerieWS.connect();
    
    // Add form validation
    const forms = document.querySelectorAll('form');
    forms.forEach(form => {
        form.addEventListener('submit', function(e) {
            const requiredFields = form.querySelectorAll('[required]');
            let isValid = true;
            
            requiredFields.forEach(field => {
                if (!field.value.trim()) {
                    isValid = false;
                    field.classList.add('border-red-500');
                } else {
                    field.classList.remove('border-red-500');
                }
            });
            
            if (!isValid) {
                e.preventDefault();
                aerieWS.showNotification({
                    level: 'error',
                    title: 'Validation Error',
                    message: 'Please fill in all required fields.'
                });
            }
        });
    });
    
    // Add loading states to buttons
    const buttons = document.querySelectorAll('button[type="submit"]');
    buttons.forEach(button => {
        button.addEventListener('click', function() {
            const originalText = button.textContent;
            button.textContent = 'Loading...';
            button.disabled = true;
            
            // Re-enable after 3 seconds (fallback)
            setTimeout(() => {
                button.textContent = originalText;
                button.disabled = false;
            }, 3000);
        });
    });
});

// Export for global access
window.aerieWS = aerieWS;