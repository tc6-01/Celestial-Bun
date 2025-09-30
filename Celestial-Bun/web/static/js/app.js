// 主应用类
class XuanxueApp {
    constructor() {
        this.currentView = 'bazi';
        this.currentBazi = null;
        this.chatHistory = [];
        this.init();
    }

    init() {
        this.bindEvents();
        this.loadDefaultData();
        this.initializeView();
    }

    // 绑定事件
    bindEvents() {
        // 导航切换
        document.querySelectorAll('.nav-item').forEach(item => {
            item.addEventListener('click', (e) => {
                this.switchView(item.dataset.view);
            });
        });

        // 基本信息表单提交
        const baziForm = document.getElementById('basic-info-form');
        if (baziForm) {
            baziForm.addEventListener('submit', (e) => {
                e.preventDefault();
                this.calculateBazi();
            });
        }

        // 出生时间变化，自动计算生肖
        const birthTimeInput = document.getElementById('birth-time');
        if (birthTimeInput) {
            birthTimeInput.addEventListener('change', () => {
                this.updateZodiac();
            });
        }

        // AI聊天功能
        const chatInput = document.getElementById('chat-input');
        const sendBtn = document.getElementById('send-btn');
        
        if (chatInput && sendBtn) {
            chatInput.addEventListener('keypress', (e) => {
                if (e.key === 'Enter') {
                    this.sendMessage();
                }
            });
            
            sendBtn.addEventListener('click', () => {
                this.sendMessage();
            });
        }

        // 建议按钮
        document.querySelectorAll('.suggestion-btn').forEach(btn => {
            btn.addEventListener('click', (e) => {
                const question = e.target.textContent;
                document.getElementById('chat-input').value = question;
                this.sendMessage();
            });
        });
    }

    // 切换视图
    switchView(viewName) {
        // 更新导航状态
        document.querySelectorAll('.nav-item').forEach(item => {
            item.classList.remove('active');
        });
        document.querySelector(`[data-view="${viewName}"]`).classList.add('active');

        // 更新视图显示
        document.querySelectorAll('.view').forEach(view => {
            view.classList.remove('active');
        });
        
        const targetView = document.getElementById(`${viewName}-view`);
        if (targetView) {
            targetView.classList.add('active');
        }

        // 更新面包屑
        const breadcrumb = document.querySelector('.breadcrumb .nav-text');
        const viewNames = {
            'bazi': '八字计算',
            'ai-reading': 'AI解读',
            'plum': '梅花易数',
            'history': '历史记录',
            'profile': '个人中心',
            'plan': '订阅计划'
        };
        if (breadcrumb) {
            breadcrumb.textContent = viewNames[viewName] || viewName;
        }

        this.currentView = viewName;
    }

    // 初始化视图
    initializeView() {
        this.switchView('bazi');
    }

    // 加载默认数据
    loadDefaultData() {
        this.updateZodiac();
    }

    // 更新生肖
    updateZodiac() {
        const birthTimeInput = document.getElementById('birth-time');
        const zodiacInput = document.getElementById('zodiac');
        
        if (birthTimeInput && zodiacInput && birthTimeInput.value) {
            const year = new Date(birthTimeInput.value).getFullYear();
            const zodiac = this.getZodiac(year);
            zodiacInput.value = zodiac;
        }
    }

    // 获取生肖
    getZodiac(year) {
        const zodiacs = ['鼠', '牛', '虎', '兔', '龙', '蛇', '马', '羊', '猴', '鸡', '狗', '猪'];
        return zodiacs[(year - 4) % 12];
    }

    // 计算八字
    async calculateBazi() {
        const form = document.getElementById('basic-info-form');
        const formData = new FormData(form);
        
        const requestData = {
            name: document.getElementById('name').value,
            gender: document.getElementById('gender').value,
            birth_time: this.formatDateTime(document.getElementById('birth-time').value)
        };

        try {
            this.showLoading('calculate-btn');
            
            const response = await fetch('/api/v1/calculate', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify(requestData)
            });

            const result = await response.json();
            
            if (result.code === 0) {
                this.currentBazi = result.data;
                this.displayBaziResult(result.data);
                this.showSuccess('八字计算成功！');
            } else {
                this.showError(result.message || '计算失败');
            }
        } catch (error) {
            console.error('Calculate bazi error:', error);
            this.showError('网络错误，请重试');
        } finally {
            this.hideLoading('calculate-btn');
        }
    }

    // 显示八字结果
    displayBaziResult(baziData) {
        const baziDisplay = document.getElementById('bazi-display');
        if (!baziDisplay) return;

        const pillars = [
            { type: '年柱', data: baziData.bazi.year },
            { type: '月柱', data: baziData.bazi.month },
            { type: '日柱', data: baziData.bazi.day },
            { type: '时柱', data: baziData.bazi.hour }
        ];

        baziDisplay.innerHTML = pillars.map(pillar => `
            <div class="pillar">
                <div class="pillar-type">${pillar.type}</div>
                <div class="pillar-tiangan">${pillar.data.tiangan}</div>
                <div class="pillar-dizhi">${pillar.data.dizhi}</div>
                <div class="pillar-wuxing">${pillar.data.wuxing}</div>
                <div class="pillar-shensha">十神</div>
                <div class="pillar-nayin">纳音：${this.getNayin(pillar.data.tiangan, pillar.data.dizhi)}</div>
            </div>
        `).join('');

        // 更新大运信息
        this.updateDayunInfo(baziData);
    }

    // 获取纳音
    getNayin(tiangan, dizhi) {
        // 简化的纳音对照表
        const nayinMap = {
            '甲子': '海中金', '乙丑': '海中金',
            '丙寅': '炉中火', '丁卯': '炉中火',
            '戊辰': '大林木', '己巳': '大林木',
            '庚午': '路旁土', '辛未': '路旁土',
            '壬申': '剑锋金', '癸酉': '剑锋金',
            '甲戌': '山头火', '乙亥': '山头火'
        };
        
        const key = tiangan + dizhi;
        return nayinMap[key] || '山头火';
    }

    // 更新大运信息
    updateDayunInfo(baziData) {
        // 这里可以根据八字数据计算大运
        // 暂时使用示例数据
    }

    // 发送聊天消息
    async sendMessage() {
        const chatInput = document.getElementById('chat-input');
        const message = chatInput.value.trim();
        
        if (!message) return;

        // 检查是否有八字数据
        if (!this.currentBazi) {
            this.showError('请先计算八字再进行AI解读');
            return;
        }

        // 添加用户消息
        this.addChatMessage('user', message);
        chatInput.value = '';

        try {
            const requestData = {
                birth_time: this.formatDateTime(document.getElementById('birth-time').value),
                question: message,
                name: document.getElementById('name').value,
                gender: document.getElementById('gender').value,
                context: this.getChatContext()
            };

            // 显示AI思考中
            const thinkingId = this.addChatMessage('ai', '思考中...', true);

            const response = await fetch('/api/v1/chat', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify(requestData)
            });

            const result = await response.json();

            // 移除思考中消息
            this.removeChatMessage(thinkingId);

            if (result.code === 0) {
                this.addChatMessage('ai', result.data.response);
                this.chatHistory.push({
                    question: message,
                    answer: result.data.response,
                    timestamp: new Date()
                });
            } else {
                this.addChatMessage('ai', '抱歉，我现在无法回答您的问题，请稍后再试。');
                this.showError(result.message || 'AI回复失败');
            }
        } catch (error) {
            console.error('Chat error:', error);
            this.addChatMessage('ai', '网络连接出现问题，请检查网络后重试。');
        }
    }

    // 添加聊天消息
    addChatMessage(role, content, isTemp = false) {
        const chatMessages = document.getElementById('chat-messages');
        if (!chatMessages) return null;

        const messageId = 'msg-' + Date.now() + Math.random().toString(36).substr(2, 9);
        const messageElement = document.createElement('div');
        messageElement.className = `message ${role}`;
        messageElement.id = messageId;
        
        const avatar = role === 'user' ? 'U' : '🤖';
        const avatarClass = role === 'user' ? 'user' : 'ai';
        
        messageElement.innerHTML = `
            <div class="message-avatar ${avatarClass}">${avatar}</div>
            <div class="message-content">${content}</div>
        `;

        chatMessages.appendChild(messageElement);
        chatMessages.scrollTop = chatMessages.scrollHeight;

        return isTemp ? messageId : null;
    }

    // 移除聊天消息
    removeChatMessage(messageId) {
        const messageElement = document.getElementById(messageId);
        if (messageElement) {
            messageElement.remove();
        }
    }

    // 获取聊天上下文
    getChatContext() {
        return this.chatHistory.slice(-3).map(item => 
            `Q: ${item.question}\nA: ${item.answer}`
        ).join('\n\n');
    }

    // 格式化日期时间
    formatDateTime(datetime) {
        if (!datetime) return '';
        const date = new Date(datetime);
        const year = date.getFullYear();
        const month = String(date.getMonth() + 1).padStart(2, '0');
        const day = String(date.getDate()).padStart(2, '0');
        const hour = String(date.getHours()).padStart(2, '0');
        const minute = String(date.getMinutes()).padStart(2, '0');
        
        return `${year}-${month}-${day} ${hour}:${minute}`;
    }

    // 显示加载状态
    showLoading(elementId) {
        const element = document.getElementById(elementId);
        if (element) {
            element.disabled = true;
            element.innerHTML = '<span class="loading"></span> 计算中...';
        }
    }

    // 隐藏加载状态
    hideLoading(elementId) {
        const element = document.getElementById(elementId);
        if (element) {
            element.disabled = false;
            element.innerHTML = '计算八字';
        }
    }

    // 显示成功消息
    showSuccess(message) {
        this.showToast(message, 'success');
    }

    // 显示错误消息
    showError(message) {
        this.showToast(message, 'error');
    }

    // 显示提示消息
    showToast(message, type = 'info') {
        // 创建toast元素
        const toast = document.createElement('div');
        toast.className = `toast toast-${type}`;
        toast.textContent = message;
        
        // 添加样式
        Object.assign(toast.style, {
            position: 'fixed',
            top: '20px',
            right: '20px',
            padding: '12px 24px',
            borderRadius: '8px',
            color: 'white',
            fontWeight: '500',
            zIndex: '10000',
            minWidth: '300px',
            boxShadow: '0 4px 12px rgba(0, 0, 0, 0.15)',
            transform: 'translateX(100%)',
            transition: 'transform 0.3s ease'
        });

        // 设置背景色
        const colors = {
            success: '#10b981',
            error: '#ef4444',
            info: '#3b82f6'
        };
        toast.style.backgroundColor = colors[type] || colors.info;

        document.body.appendChild(toast);

        // 显示动画
        setTimeout(() => {
            toast.style.transform = 'translateX(0)';
        }, 100);

        // 自动隐藏
        setTimeout(() => {
            toast.style.transform = 'translateX(100%)';
            setTimeout(() => {
                document.body.removeChild(toast);
            }, 300);
        }, 3000);
    }
}

// 初始化应用
document.addEventListener('DOMContentLoaded', () => {
    window.app = new XuanxueApp();
});

// 导出工具函数
window.XuanxueUtils = {
    // 获取生肖
    getZodiac: function(year) {
        const zodiacs = ['鼠', '牛', '虎', '兔', '龙', '蛇', '马', '羊', '猴', '鸡', '狗', '猪'];
        return zodiacs[(year - 4) % 12];
    },

    // 格式化日期
    formatDate: function(date) {
        const d = new Date(date);
        const year = d.getFullYear();
        const month = String(d.getMonth() + 1).padStart(2, '0');
        const day = String(d.getDate()).padStart(2, '0');
        return `${year}-${month}-${day}`;
    },

    // 格式化时间
    formatTime: function(date) {
        const d = new Date(date);
        const hour = String(d.getHours()).padStart(2, '0');
        const minute = String(d.getMinutes()).padStart(2, '0');
        return `${hour}:${minute}`;
    },

    // 验证表单
    validateForm: function(formData) {
        const errors = [];
        
        if (!formData.name || formData.name.trim().length === 0) {
            errors.push('请输入姓名');
        }
        
        if (!formData.birth_time) {
            errors.push('请选择出生时间');
        }
        
        return {
            isValid: errors.length === 0,
            errors: errors
        };
    },

    // 本地存储工具
    storage: {
        set: function(key, value) {
            try {
                localStorage.setItem(key, JSON.stringify(value));
            } catch (e) {
                console.error('Storage set error:', e);
            }
        },
        
        get: function(key, defaultValue = null) {
            try {
                const item = localStorage.getItem(key);
                return item ? JSON.parse(item) : defaultValue;
            } catch (e) {
                console.error('Storage get error:', e);
                return defaultValue;
            }
        },
        
        remove: function(key) {
            try {
                localStorage.removeItem(key);
            } catch (e) {
                console.error('Storage remove error:', e);
            }
        }
    }
};