/**
 * C-Slimmer 前端主逻辑
 * 负责 UI 状态管理和与 Go 后端的通信
 */

// 导入 Wails 运行时
import { StartScan, StartClean, MinimizeWindow, CloseWindow } from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

// ===== 状态管理 =====
const state = {
    currentPage: 'scan',
    scanResult: null,
    selectedItems: new Set(),
    isScanning: false,
    isCleaning: false
};

// ===== DOM 元素 =====
const elements = {
    scanPage: document.getElementById('scanPage'),
    resultPage: document.getElementById('resultPage'),
    completePage: document.getElementById('completePage'),
    scanStatus: document.getElementById('scanStatus'),
    resultSize: document.getElementById('resultSize'),
    resultMessage: document.getElementById('resultMessage'),
    resultList: document.getElementById('resultList'),
    completeSize: document.getElementById('completeSize'),
    minimizeBtn: document.getElementById('minimizeBtn'),
    closeBtn: document.getElementById('closeBtn'),
    cleanBtn: document.getElementById('cleanBtn'),
    exitBtn: document.getElementById('exitBtn')
};

// ===== 工具函数 =====

/**
 * 格式化文件大小
 * @param {number} bytes 字节数
 * @returns {string} 格式化后的大小
 */
function formatSize(bytes) {
    if (bytes === 0) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(1024));
    return (bytes / Math.pow(1024, i)).toFixed(i > 1 ? 1 : 0) + ' ' + units[i];
}

/**
 * 切换页面
 * @param {string} pageName 页面名称
 */
function switchPage(pageName) {
    const pages = ['scan', 'result', 'complete'];
    pages.forEach(name => {
        const page = elements[name + 'Page'];
        if (page) {
            page.classList.toggle('active', name === pageName);
        }
    });
    state.currentPage = pageName;

    // 根据页面状态切换背景
    document.body.classList.remove('healthy', 'warning');
    if (pageName === 'complete') {
        document.body.classList.add('healthy');
    } else if (pageName === 'result' && state.scanResult?.totalSize > 1024 * 1024 * 1024) {
        document.body.classList.add('warning');
    }
}

/**
 * 获取结果文案
 * @param {number} size 可释放空间大小（字节）
 * @returns {string} 提示文案
 */
function getResultMessage(size) {
    const sizeGB = size / (1024 * 1024 * 1024);
    const sizeMB = size / (1024 * 1024);

    if (sizeGB >= 1) {
        return '建议立即瘦身';
    } else if (sizeMB >= 100) {
        return '可适当清理';
    } else {
        return '电脑很干净';
    }
}

/**
 * 渲染扫描结果列表
 * @param {Array} items 扫描项目列表
 */
function renderResultList(items) {
    elements.resultList.innerHTML = items.map(item => `
        <div class="result-item" data-id="${item.id}">
            <input 
                type="checkbox" 
                class="result-item-checkbox" 
                id="item-${item.id}"
                ${item.selected ? 'checked' : ''}
                data-path="${item.path}"
            >
            <div class="result-item-info">
                <div class="result-item-name">${item.name}</div>
                <div class="result-item-desc">${item.description}</div>
            </div>
            <div class="result-item-size">${formatSize(item.size)}</div>
        </div>
    `).join('');

    // 绑定复选框事件
    document.querySelectorAll('.result-item-checkbox').forEach(checkbox => {
        checkbox.addEventListener('change', handleCheckboxChange);
    });
}

/**
 * 处理复选框变化
 */
function handleCheckboxChange(e) {
    const checkbox = e.target;
    const itemId = checkbox.id.replace('item-', '');
    const path = checkbox.dataset.path;

    if (checkbox.checked) {
        state.selectedItems.add(path);
    } else {
        state.selectedItems.delete(path);
    }

    updateTotalSize();
}

/**
 * 更新选中的总大小
 */
function updateTotalSize() {
    if (!state.scanResult) return;

    let totalSize = 0;
    state.scanResult.items.forEach(item => {
        const checkbox = document.getElementById(`item-${item.id}`);
        if (checkbox && checkbox.checked) {
            totalSize += item.size;
        }
    });

    elements.resultSize.textContent = formatSize(totalSize);
    elements.resultMessage.textContent = getResultMessage(totalSize);
}

// ===== 事件处理 =====

/**
 * 开始扫描
 */
async function startScan() {
    if (state.isScanning) return;
    state.isScanning = true;

    try {
        // 调用后端扫描方法
        const result = await StartScan();
        state.scanResult = result;

        // 初始化选中项
        state.selectedItems.clear();
        result.items.forEach(item => {
            if (item.selected) {
                state.selectedItems.add(item.path);
            }
        });

        // 显示结果
        elements.resultSize.textContent = formatSize(result.totalSize);
        elements.resultMessage.textContent = getResultMessage(result.totalSize);
        renderResultList(result.items);

        switchPage('result');
    } catch (error) {
        console.error('扫描失败:', error);
        elements.scanStatus.textContent = '扫描出错，请重试';
    } finally {
        state.isScanning = false;
    }
}

/**
 * 开始清理
 */
async function startClean() {
    if (state.isCleaning || state.selectedItems.size === 0) return;
    state.isCleaning = true;

    elements.cleanBtn.textContent = '正在清理...';
    elements.cleanBtn.disabled = true;

    try {
        // 获取选中的路径
        const paths = Array.from(state.selectedItems).join(';');

        // 调用后端清理方法
        const result = await StartClean(paths);

        // 显示完成页面
        elements.completeSize.textContent = `成功释放 ${formatSize(result.totalCleaned)} 空间`;
        switchPage('complete');
    } catch (error) {
        console.error('清理失败:', error);
        elements.cleanBtn.textContent = '清理出错，请重试';
    } finally {
        state.isCleaning = false;
        elements.cleanBtn.disabled = false;
        elements.cleanBtn.innerHTML = `
            <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor">
                <path d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"/>
            </svg>
            一键变绿
        `;
    }
}

// ===== 事件监听 =====

// 扫描进度事件
EventsOn('scan:progress', (progress) => {
    elements.scanStatus.textContent = progress.message;
});

// 清理进度事件
EventsOn('clean:progress', (progress) => {
    elements.cleanBtn.textContent = `${progress.message} (${progress.percent.toFixed(0)}%)`;
});

// 窗口控制按钮
elements.minimizeBtn.addEventListener('click', () => MinimizeWindow());
elements.closeBtn.addEventListener('click', () => CloseWindow());
elements.cleanBtn.addEventListener('click', startClean);
elements.exitBtn.addEventListener('click', () => CloseWindow());

// ===== 初始化 =====

// 应用启动后自动开始扫描（PRD 要求）
document.addEventListener('DOMContentLoaded', () => {
    // 延迟一点开始扫描，确保 UI 已渲染
    setTimeout(startScan, 500);
});
