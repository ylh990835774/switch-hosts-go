<script>
    import { onMount } from 'svelte';
    import { 
        GetConfig, 
        SaveConfig, 
        GetData, 
        SaveData, 
        ApplyHosts, 
        CheckElevated, 
        ListBackups, 
        RestoreBackup 
    } from '../wailsjs/go/main/App';

    // 核心数据状态
    let config = { marker_prefix: 'switch-host-go', auto_backup: true, max_backups: 50 };
    let data = { groups: [] };
    let isElevated = false;
    let backups = [];
    let searchPattern = '';

    // UI 交互状态
    let selectedGroupIdx = -1;
    let selectedRecordIdx = -1; // -1 表示选中目录，>=0 表示选中具体分组
    let isSaving = false;
    let applyLoading = false;
    let toast = { show: false, message: '', type: 'success' };
    
    // 弹窗状态
    let modal = { show: false, type: '', title: '', value: '', targetIdx: -1, parentIdx: -1, extraValue: '' };
    let backupModalShow = false;

    // 统计数据
    let stats = { total: 0, enabled: 0 };

    onMount(async () => {
        try {
            isElevated = await CheckElevated();
            config = await GetConfig();
            data = await GetData();
            
            // 自动选中上次活跃的目录或第一个目录
            if (data.groups && data.groups.length > 0) {
                selectedGroupIdx = 0;
                if (config.last_active_group) {
                    const idx = data.groups.findIndex(g => g.id === config.last_active_group);
                    if (idx !== -1) selectedGroupIdx = idx;
                }
            }
            calculateStats();
            loadBackups();
        } catch (e) {
            showToast('初始化数据失败: ' + e, 'error');
        }
    });

    async function loadBackups() {
        try {
            backups = await ListBackups();
        } catch (e) {
            console.error('加载备份失败:', e);
        }
    }

    function calculateStats() {
        let total = 0;
        let enabled = 0;
        if (data.groups) {
            data.groups.forEach(g => {
                if (g.records) {
                    g.records.forEach(r => {
                        if (r.entries) {
                            r.entries.forEach(e => {
                                total++;
                                if (g.enabled && r.enabled && e.enabled) {
                                    enabled++;
                                }
                            });
                        }
                    });
                }
            });
        }
        stats = { total, enabled };
    }

    // 防抖自动保存
    let saveTimer;
    function triggerAutoSave() {
        isSaving = true;
        clearTimeout(saveTimer);
        saveTimer = setTimeout(async () => {
            try {
                await SaveData(data);
                calculateStats();
            } catch (e) {
                showToast('自动保存失败: ' + e, 'error');
            } finally {
                isSaving = false;
            }
        }, 500);
    }

    async function forceSave() {
        clearTimeout(saveTimer);
        try {
            await SaveData(data);
            calculateStats();
        } catch (e) {
            showToast('保存数据失败: ' + e, 'error');
        }
    }

    function showToast(message, type = 'success') {
        toast = { show: true, message, type };
        setTimeout(() => {
            toast.show = false;
        }, 3000);
    }

    // 切换目录选中
    async function selectGroup(gIdx) {
        await forceSave();
        selectedGroupIdx = gIdx;
        selectedRecordIdx = -1; // 默认展示目录概览

        // 记忆上次活跃目录
        if (data.groups[gIdx]) {
            config.last_active_group = data.groups[gIdx].id;
            await SaveConfig(config);
        }
    }

    // 切换分组选中
    async function selectRecord(gIdx, rIdx) {
        await forceSave();
        selectedGroupIdx = gIdx;
        selectedRecordIdx = rIdx;
    }

    // 新增目录
    async function handleAddGroup() {
        modal = {
            show: true,
            type: 'add-group',
            title: '新建环境目录',
            value: '',
            targetIdx: -1,
            parentIdx: -1,
            extraValue: ''
        };
    }

    // 新增分组
    function handleAddRecord() {
        if (selectedGroupIdx === -1) {
            showToast('请先选择或创建环境目录', 'error');
            return;
        }
        modal = {
            show: true,
            type: 'add-record',
            title: `在「${data.groups[selectedGroupIdx].name}」中新建分组`,
            value: '',
            targetIdx: -1,
            parentIdx: selectedGroupIdx,
            extraValue: ''
        };
    }

    // 确认模态框操作
    async function confirmModal() {
        const name = modal.value.trim();
        if (!name && modal.type !== 'paste-import') {
            showToast('名称不能为空', 'error');
            return;
        }

        if (modal.type === 'add-group') {
            // 新增目录
            const newGroup = {
                id: crypto.randomUUID ? crypto.randomUUID() : Math.random().toString(36).substring(2),
                name: name,
                enabled: true,
                records: []
            };
            data.groups = [...data.groups, newGroup];
            selectedGroupIdx = data.groups.length - 1;
            selectedRecordIdx = -1;
            showToast('新建目录成功');
        } else if (modal.type === 'add-record') {
            // 新增分组
            const newRecord = {
                id: crypto.randomUUID ? crypto.randomUUID() : Math.random().toString(36).substring(2),
                name: name,
                enabled: true,
                entries: [],
                created_at: new Date().toISOString(),
                updated_at: new Date().toISOString()
            };
            const g = data.groups[modal.parentIdx];
            g.records = [...g.records, newRecord];
            data.groups = [...data.groups];
            selectedRecordIdx = g.records.length - 1;
            showToast('新建分组成功');
        } else if (modal.type === 'rename-group') {
            data.groups[modal.targetIdx].name = name;
            data.groups = [...data.groups];
            showToast('目录已重命名');
        } else if (modal.type === 'rename-record') {
            data.groups[modal.parentIdx].records[modal.targetIdx].name = name;
            data.groups = [...data.groups];
            showToast('分组已重命名');
        } else if (modal.type === 'paste-import') {
            // 导入解析
            const text = modal.value;
            if (!text.trim()) {
                showToast('输入内容不能为空', 'error');
                return;
            }
            const lines = text.split('\n');
            const entriesToAdd = [];
            lines.forEach(line => {
                let cleanLine = line.trim();
                if (!cleanLine) return;
                
                // 提取注释
                let comment = '';
                const hashIdx = cleanLine.indexOf('#');
                if (hashIdx !== -1) {
                    comment = cleanLine.substring(hashIdx + 1).trim();
                    cleanLine = cleanLine.substring(0, hashIdx).trim();
                }

                if (!cleanLine) return;
                
                const parts = cleanLine.split(/\s+/);
                if (parts.length >= 2) {
                    const ip = parts[0];
                    for (let i = 1; i < parts.length; i++) {
                        const host = parts[i];
                        entriesToAdd.push({ ip, host, enabled: true, comment });
                    }
                }
            });

            if (entriesToAdd.length === 0) {
                showToast('未解析到有效的 hosts 条目', 'error');
                return;
            }

            const rec = data.groups[selectedGroupIdx].records[selectedRecordIdx];
            rec.entries = [...rec.entries, ...entriesToAdd];
            data.groups = [...data.groups];
            showToast(`成功导入 ${entriesToAdd.length} 条记录`);
        }

        modal.show = false;
        await forceSave();
    }

    // 目录删除
    async function deleteGroup(gIdx, e) {
        e.stopPropagation();
        if (!confirm(`确定删除目录「${data.groups[gIdx].name}」及其下所有分组吗？`)) return;
        
        data.groups.splice(gIdx, 1);
        data.groups = [...data.groups];
        
        if (selectedGroupIdx === gIdx) {
            selectedGroupIdx = data.groups.length > 0 ? 0 : -1;
            selectedRecordIdx = -1;
        } else if (selectedGroupIdx > gIdx) {
            selectedGroupIdx--;
        }
        showToast('目录已删除');
        await forceSave();
    }

    // 分组删除
    async function deleteRecord(gIdx, rIdx, e) {
        e.stopPropagation();
        const rName = data.groups[gIdx].records[rIdx].name;
        if (!confirm(`确定删除分组「${rName}」吗？`)) return;
        
        data.groups[gIdx].records.splice(rIdx, 1);
        data.groups = [...data.groups];
        
        if (selectedGroupIdx === gIdx && selectedRecordIdx === rIdx) {
            selectedRecordIdx = -1;
        } else if (selectedGroupIdx === gIdx && selectedRecordIdx > rIdx) {
            selectedRecordIdx--;
        }
        showToast('分组已删除');
        await forceSave();
    }

    // 目录重命名
    function renameGroup(gIdx, e) {
        e.stopPropagation();
        modal = {
            show: true,
            type: 'rename-group',
            title: '重命名环境目录',
            value: data.groups[gIdx].name,
            targetIdx: gIdx,
            parentIdx: -1,
            extraValue: ''
        };
    }

    // 分组重命名
    function renameRecord(gIdx, rIdx, e) {
        e.stopPropagation();
        modal = {
            show: true,
            type: 'rename-record',
            title: '重命名分组',
            value: data.groups[gIdx].records[rIdx].name,
            targetIdx: rIdx,
            parentIdx: gIdx,
            extraValue: ''
        };
    }

    // 一键应用到系统 Hosts
    async function applyHosts() {
        applyLoading = true;
        try {
            await forceSave();
            await ApplyHosts();
            showToast('已成功应用到系统 hosts 文件！');
            loadBackups();
        } catch (e) {
            showToast('应用失败: ' + e, 'error');
        } finally {
            applyLoading = false;
        }
    }

    // 条目行编辑
    function addEntry() {
        const rec = data.groups[selectedGroupIdx].records[selectedRecordIdx];
        rec.entries = [...rec.entries, { ip: '', host: '', enabled: true, comment: '' }];
        data.groups = [...data.groups];
        triggerAutoSave();
    }

    function removeEntry(eIdx) {
        const rec = data.groups[selectedGroupIdx].records[selectedRecordIdx];
        rec.entries.splice(eIdx, 1);
        data.groups = [...data.groups];
        triggerAutoSave();
    }

    function cleanEmptyEntries() {
        const rec = data.groups[selectedGroupIdx].records[selectedRecordIdx];
        const oldLen = rec.entries.length;
        rec.entries = rec.entries.filter(e => e.ip.trim() || e.host.trim());
        data.groups = [...data.groups];
        const cleanedCount = oldLen - rec.entries.length;
        if (cleanedCount > 0) {
            showToast(`已清理 ${cleanedCount} 条空记录`);
            triggerAutoSave();
        } else {
            showToast('未发现空行', 'warning');
        }
    }

    function openPasteModal() {
        modal = {
            show: true,
            type: 'paste-import',
            title: '粘贴导入 hosts 格式文本',
            value: '',
            targetIdx: -1,
            parentIdx: -1,
            extraValue: ''
        };
    }

    // 备份恢复
    async function restoreBackup(bName) {
        if (!confirm(`确定要将 Hosts 系统恢复至备份「${bName}」吗？\n当前所有未保存的应用配置将被覆盖。`)) return;
        try {
            await RestoreBackup(bName);
            showToast('已成功恢复系统 hosts 备份');
            backupModalShow = false;
        } catch (e) {
            showToast('恢复备份失败: ' + e, 'error');
        }
    }

    // 判断 IP 格式
    function isInvalidIp(ip) {
        if (!ip) return false; // 空不标红，留给清理
        // 简单 IPv4 & IPv6 正则
        const ipv4Reg = /^(25[0-5]|2[0-4]\d|[0-1]?\d?\d)(\.(25[0-5]|2[0-4]\d|[0-1]?\d?\d)){3}$/;
        const ipv6Reg = /^([\da-fA-F]{1,4}:){7}[\da-fA-F]{1,4}$|^:((:[0-9a-fA-F]{1,4}){1,7}|:)$|^[0-9a-fA-F]{1,4}:(?::[0-9a-fA-F]{1,4}){1,6}$/;
        return !ipv4Reg.test(ip) && !ipv6Reg.test(ip) && ip !== 'localhost';
    }

    // 过滤树形列表
    $: filteredGroups = data.groups.map(g => {
        const matchG = g.name.toLowerCase().includes(searchPattern.toLowerCase());
        const filteredRecords = g.records.filter(r => {
            const matchR = r.name.toLowerCase().includes(searchPattern.toLowerCase());
            const hasMatchEntry = r.entries && r.entries.some(e => 
                e.ip.toLowerCase().includes(searchPattern.toLowerCase()) || 
                e.host.toLowerCase().includes(searchPattern.toLowerCase())
            );
            return matchR || hasMatchEntry || matchG;
        });
        
        if (matchG || filteredRecords.length > 0) {
            return { ...g, records: filteredRecords, isMatch: true };
        }
        return { ...g, records: [], isMatch: false };
    }).filter(g => g.isMatch);

</script>

<div class="app-container">
    <!-- 侧边栏 -->
    <aside class="sidebar">
        <div class="sidebar-header">
            <div class="app-logo">
                <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="2.5">
                    <path d="M4 15s1-1 4-1 5 2 8 2 4-1 4-1V3s-1 1-4 1-5-2-8-2-4 1-4 1z"/>
                    <line x1="4" y1="22" x2="4" y2="15"/>
                </svg>
                <span>Switch Host Go</span>
            </div>
            <div class="search-box">
                <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
                    <circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/>
                </svg>
                <input type="text" placeholder="快速过滤环境/域名/IP" bind:value={searchPattern} />
            </div>
        </div>

        <nav class="tree-nav">
            {#each filteredGroups as g, gIdx}
                <div class="group-item {selectedGroupIdx === gIdx && selectedRecordIdx === -1 ? 'active' : ''}" on:click={() => selectGroup(gIdx)}>
                    <div class="group-summary">
                        <span class="folder-icon">
                            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
                                <path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>
                            </svg>
                        </span>
                        <span class="item-name">{g.name}</span>
                        <div class="item-actions">
                            <button class="icon-btn edit-btn" on:click={(e) => renameGroup(gIdx, e)} title="重命名">
                                <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
                            </button>
                            <button class="icon-btn danger-btn" on:click={(e) => deleteGroup(gIdx, e)} title="删除">
                                <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
                            </button>
                            <label class="switch" on:click={(e) => e.stopPropagation()}>
                                <input type="checkbox" bind:checked={g.enabled} on:change={triggerAutoSave} />
                                <span class="slider"></span>
                            </label>
                        </div>
                    </div>
                </div>

                <div class="records-list">
                    {#each g.records as r, rIdx}
                        <div class="record-item {selectedGroupIdx === gIdx && selectedRecordIdx === rIdx ? 'active' : ''}" on:click={() => selectRecord(gIdx, rIdx)}>
                            <span class="doc-icon">
                                <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                                    <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/>
                                </svg>
                            </span>
                            <span class="item-name">{r.name}</span>
                            <span class="count-badge">{r.entries ? r.entries.length : 0}</span>
                            <div class="item-actions">
                                <button class="icon-btn edit-btn" on:click={(e) => renameRecord(gIdx, rIdx, e)} title="重命名">
                                    <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 20h9"/><path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"/></svg>
                                </button>
                                <button class="icon-btn danger-btn" on:click={(e) => deleteRecord(gIdx, rIdx, e)} title="删除">
                                    <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
                                </button>
                                <label class="switch" on:click={(e) => e.stopPropagation()}>
                                    <input type="checkbox" bind:checked={r.enabled} on:change={triggerAutoSave} />
                                    <span class="slider"></span>
                                </label>
                            </div>
                        </div>
                    {/each}
                </div>
            {/each}
        </nav>

        <div class="sidebar-footer">
            <button class="add-btn-primary" on:click={handleAddGroup}>
                <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
                    <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
                </svg>
                <span>新建环境目录</span>
            </button>
            <button class="add-btn-secondary" on:click={handleAddRecord}>
                <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
                    <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
                </svg>
                <span>新建配置分组</span>
            </button>
        </div>
    </aside>

    <!-- 主工作区 -->
    <main class="main-content">
        <!-- 头部操作条 -->
        <header class="main-header">
            <div class="header-info">
                {#if selectedGroupIdx !== -1 && data.groups[selectedGroupIdx]}
                    <h2>{data.groups[selectedGroupIdx].name}</h2>
                    {#if selectedRecordIdx !== -1 && data.groups[selectedGroupIdx].records[selectedRecordIdx]}
                        <span class="breadcrumb-sep">/</span>
                        <span class="active-subname">{data.groups[selectedGroupIdx].records[selectedRecordIdx].name}</span>
                    {/if}
                {:else}
                    <h2>主面板</h2>
                {/if}
            </div>
            
            <div class="header-actions">
                <span class="save-status {isSaving ? 'visible' : ''}">
                    <span class="spinner-small"></span> 自动同步中...
                </span>
                <button class="apply-button {applyLoading ? 'loading' : ''}" on:click={applyHosts} disabled={applyLoading}>
                    {#if applyLoading}
                        <span class="spinner"></span> 正在写入...
                    {:else}
                        <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
                            <polyline points="20 6 9 17 4 12"/>
                        </svg>
                        <span>应用至系统 Hosts</span>
                    {/if}
                </button>
            </div>
        </header>

        <!-- 内容区域 -->
        <section class="content-body">
            {#if selectedGroupIdx === -1}
                <div class="empty-state">
                    <svg viewBox="0 0 24 24" width="64" height="64" fill="none" stroke="currentColor" stroke-width="1.5">
                        <circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><line x1="12" y1="17" x2="12.01" y2="17"/>
                    </svg>
                    <h3>选择左侧环境目录或具体分组开始配置</h3>
                    <p>通过三级结构「环境目录 → 配置分组 → IP/域名记录」管理系统 hosts，支持防抖刷盘及安全备份</p>
                </div>
            {:else if selectedRecordIdx === -1}
                <!-- 目录概览视图 -->
                <div class="group-overview">
                    <div class="overview-header">
                        <h3>环境目录下的分组概览</h3>
                        <span class="badge">{data.groups[selectedGroupIdx].records.length} 个配置分组</span>
                    </div>

                    <div class="cards-grid">
                        {#each data.groups[selectedGroupIdx].records as r, rIdx}
                            <div class="overview-card {r.enabled ? '' : 'disabled'}" on:click={() => selectRecord(selectedGroupIdx, rIdx)}>
                                <div class="card-top">
                                    <h4>{r.name}</h4>
                                    <label class="switch" on:click={(e) => e.stopPropagation()}>
                                        <input type="checkbox" bind:checked={r.enabled} on:change={triggerAutoSave} />
                                        <span class="slider"></span>
                                    </label>
                                </div>
                                <div class="card-details">
                                    {#if r.entries && r.entries.length > 0}
                                        <div class="entries-preview">
                                            {#each r.entries.slice(0, 5) as entry}
                                                <div class="preview-row {entry.enabled ? '' : 'entry-disabled'}">
                                                    <span class="preview-ip">{entry.ip || '空'}</span>
                                                    <span class="preview-host">{entry.host || '空'}</span>
                                                </div>
                                            {/each}
                                            {#if r.entries.length > 5}
                                                <div class="preview-more">还有 {r.entries.length - 5} 条记录...</div>
                                            {/if}
                                        </div>
                                    {:else}
                                        <span class="empty-preview">（暂无记录条目，点击进行配置）</span>
                                    {/if}
                                </div>
                            </div>
                        {/each}
                        <div class="add-card" on:click={handleAddRecord}>
                            <svg viewBox="0 0 24 24" width="28" height="28" fill="none" stroke="currentColor" stroke-width="2">
                                <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
                            </svg>
                            <span>添加新配置分组</span>
                        </div>
                    </div>
                </div>
            {:else}
                <!-- 具体分组编辑视图 -->
                {@const activeRecord = data.groups[selectedGroupIdx].records[selectedRecordIdx]}
                <div class="editor-view">
                    <div class="editor-header">
                        <span class="record-meta">最近更新: {activeRecord.updated_at ? new Date(activeRecord.updated_at).toLocaleString() : '无'}</span>
                    </div>

                    <div class="table-container">
                        <table class="hosts-table">
                            <thead>
                                <tr>
                                    <th width="50" style="text-align: center;">启用</th>
                                    <th>IP 地址</th>
                                    <th>域名 / 主机名</th>
                                    <th>备注描述</th>
                                    <th width="60" style="text-align: center;">操作</th>
                                </tr>
                            </thead>
                            <tbody>
                                {#each activeRecord.entries as entry, eIdx}
                                    <tr class={entry.enabled ? '' : 'row-disabled'}>
                                        <td style="text-align: center;">
                                            <input type="checkbox" bind:checked={entry.enabled} on:change={triggerAutoSave} />
                                        </td>
                                        <td>
                                            <input type="text" placeholder="例如 127.0.0.1" 
                                                   class={isInvalidIp(entry.ip) ? 'input-error' : ''} 
                                                   bind:value={entry.ip} on:input={triggerAutoSave} />
                                        </td>
                                        <td>
                                            <input type="text" placeholder="例如 example.com" 
                                                   bind:value={entry.host} on:input={triggerAutoSave} />
                                        </td>
                                        <td>
                                            <input type="text" placeholder="添加备注..." 
                                                   bind:value={entry.comment} on:input={triggerAutoSave} />
                                        </td>
                                        <td style="text-align: center;">
                                            <button class="action-delete" on:click={() => removeEntry(eIdx)} title="删除行">
                                                <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                                                    <polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>
                                                </svg>
                                            </button>
                                        </td>
                                    </tr>
                                {/each}
                                {#if activeRecord.entries.length === 0}
                                    <tr>
                                        <td colspan="5" class="empty-table-msg">
                                            暂无记录，请点击下方「添加条目」或「粘贴导入」
                                        </td>
                                    </tr>
                                {/if}
                            </tbody>
                        </table>
                    </div>

                    <div class="editor-actions-row">
                        <button class="control-btn primary" on:click={addEntry}>
                            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                                <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
                            </svg>
                            <span>添加条目</span>
                        </button>
                        <button class="control-btn secondary" on:click={openPasteModal}>
                            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                                <path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2"/>
                                <rect x="8" y="2" width="8" height="4" rx="1" ry="1"/>
                            </svg>
                            <span>批量粘贴导入</span>
                        </button>
                        <button class="control-btn warning" on:click={cleanEmptyEntries}>
                            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2">
                                <polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/>
                            </svg>
                            <span>清理空行</span>
                        </button>
                    </div>
                </div>
            {/if}
        </section>

        <!-- 底部状态栏 -->
        <footer class="status-bar">
            <div class="status-left">
                <span>共 {stats.total} 条配置</span>
                <span class="status-sep">|</span>
                <span>已启用 {stats.enabled} 条</span>
            </div>

            <div class="status-center">
                <button class="backup-trigger-btn" on:click={() => { backupModalShow = true; loadBackups(); }}>
                    <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                        <circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/>
                    </svg>
                    <span>备份历史 ({backups.length})</span>
                </button>
            </div>

            <div class="status-right">
                <span class="privilege-indicator {isElevated ? 'elevated' : 'unelevated'}">
                    <span class="indicator-dot"></span>
                    <span>{isElevated ? '管理员权限' : '普通用户权限'}</span>
                </span>
            </div>
        </footer>
    </main>
</div>

<!-- 流畅 Toast 提示 -->
{#if toast.show}
    <div class="toast-message {toast.type}">
        {#if toast.type === 'success'}
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5"><polyline points="20 6 9 17 4 12"/></svg>
        {:else if toast.type === 'error'}
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5"><circle cx="12" cy="12" r="10"/><line x1="15" y1="9" x2="9" y2="15"/><line x1="9" y1="9" x2="15" y2="15"/></svg>
        {:else}
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2.5"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg>
        {/if}
        <span>{toast.message}</span>
    </div>
{/if}

<!-- 通用精美弹窗 -->
{#if modal.show}
    <div class="modal-overlay" on:click={() => modal.show = false}>
        <div class="modal-card" on:click={(e) => e.stopPropagation()}>
            <div class="modal-header">
                <h3>{modal.title}</h3>
                <button class="close-btn" on:click={() => modal.show = false}>&times;</button>
            </div>
            <div class="modal-body">
                {#if modal.type === 'paste-import'}
                    <textarea placeholder="格式 1：127.0.0.1 example.com
格式 2：192.168.1.1 web.dev api.dev # 备注注释" 
                              bind:value={modal.value} rows="10" class="import-textarea"></textarea>
                {:else}
                    <input type="text" placeholder="输入名称..." bind:value={modal.value} 
                           on:keydown={(e) => e.key === 'Enter' && confirmModal()} 
                           class="modal-input" autofocus />
                {/if}
            </div>
            <div class="modal-footer">
                <button class="modal-btn secondary" on:click={() => modal.show = false}>取消</button>
                <button class="modal-btn primary" on:click={confirmModal}>确定</button>
            </div>
        </div>
    </div>
{/if}

<!-- 备份管理弹窗 -->
{#if backupModalShow}
    <div class="modal-overlay" on:click={() => backupModalShow = false}>
        <div class="modal-card backup-modal" on:click={(e) => e.stopPropagation()}>
            <div class="modal-header">
                <h3>系统 Hosts 备份历史</h3>
                <button class="close-btn" on:click={() => backupModalShow = false}>&times;</button>
            </div>
            <div class="modal-body">
                <p class="modal-subtitle">每次应用修改前均会自动创建备份。点击可将系统 hosts 回滚到选中时刻的状态。</p>
                <div class="backups-list">
                    {#each backups as b}
                        <div class="backup-row-item">
                            <div class="backup-meta">
                                <span class="backup-time">{b.time}</span>
                                <span class="backup-size">{(b.size / 1024).toFixed(2)} KB</span>
                            </div>
                            <button class="restore-btn" on:click={() => restoreBackup(b.name)}>
                                <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2">
                                    <path d="M2.5 2v6h6M21.5 22v-6h-6"/><path d="M22 11.5A10 10 0 0 0 9.5 3.5L2.5 8m19.5 8l-7 4.5A10 10 0 0 1 2 12.5"/>
                                </svg>
                                <span>恢复至此状态</span>
                            </button>
                        </div>
                    {/each}
                    {#if backups.length === 0}
                        <div class="empty-backups">暂无历史备份，点击「应用」后将自动生成首个备份</div>
                    {/if}
                </div>
            </div>
            <div class="modal-footer">
                <button class="modal-btn secondary" on:click={() => backupModalShow = false}>关闭</button>
            </div>
        </div>
    </div>
{/if}

<style>
    /* CSS 变量与重置 */
    :global(html), :global(#app) {
        background-color: #0f121d !important;
        margin: 0;
        padding: 0;
        height: 100vh;
        overflow: hidden;
    }
    
    .app-container {
        display: flex;
        width: 100vw;
        height: 100vh;
        color: #e2e8f0;
        background-color: #0f121d;
        font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", sans-serif;
    }

    /* 侧边栏 */
    .sidebar {
        width: 280px;
        min-width: 280px;
        background: rgba(20, 24, 38, 0.85);
        border-right: 1px solid rgba(255, 255, 255, 0.06);
        display: flex;
        flex-direction: column;
        height: 100%;
        box-sizing: border-box;
    }

    .sidebar-header {
        padding: 16px;
        border-bottom: 1px solid rgba(255, 255, 255, 0.05);
    }

    .app-logo {
        display: flex;
        align-items: center;
        gap: 8px;
        font-size: 16px;
        font-weight: 700;
        color: #8b5cf6;
        margin-bottom: 16px;
    }

    .search-box {
        display: flex;
        align-items: center;
        background: rgba(255, 255, 255, 0.04);
        border: 1px solid rgba(255, 255, 255, 0.08);
        border-radius: 8px;
        padding: 6px 10px;
        gap: 8px;
    }

    .search-box input {
        background: transparent;
        border: none;
        color: #e2e8f0;
        font-size: 13px;
        outline: none;
        width: 100%;
    }

    .search-box svg {
        color: #64748b;
    }

    .tree-nav {
        flex: 1;
        overflow-y: auto;
        padding: 12px 8px;
        display: flex;
        flex-direction: column;
        gap: 4px;
    }

    /* 树形节点样式 */
    .group-item {
        border-radius: 6px;
        cursor: pointer;
        transition: background 0.2s;
    }

    .group-summary {
        display: flex;
        align-items: center;
        padding: 8px 10px;
        gap: 8px;
    }

    .group-item:hover, .record-item:hover {
        background: rgba(255, 255, 255, 0.04);
    }

    .group-item.active {
        background: rgba(139, 92, 246, 0.15);
        color: #c084fc;
        border: 1px solid rgba(139, 92, 246, 0.3);
    }

    .folder-icon {
        color: #a855f7;
        display: flex;
        align-items: center;
    }

    .doc-icon {
        color: #64748b;
        display: flex;
        align-items: center;
    }

    .item-name {
        flex: 1;
        font-size: 13.5px;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
        text-align: left;
    }

    .item-actions {
        display: flex;
        align-items: center;
        gap: 6px;
        opacity: 0;
        transition: opacity 0.2s;
    }

    .group-summary:hover .item-actions, .record-item:hover .item-actions {
        opacity: 1;
    }

    .icon-btn {
        background: transparent;
        border: none;
        color: #64748b;
        cursor: pointer;
        padding: 2px;
        border-radius: 4px;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .icon-btn:hover {
        background: rgba(255, 255, 255, 0.08);
        color: #f1f5f9;
    }

    .icon-btn.danger-btn:hover {
        color: #ef4444;
        background: rgba(239, 68, 68, 0.12);
    }

    /* 开关 Slider */
    .switch {
        position: relative;
        display: inline-block;
        width: 24px;
        height: 14px;
    }

    .switch input {
        opacity: 0;
        width: 0;
        height: 0;
    }

    .slider {
        position: absolute;
        cursor: pointer;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background-color: #334155;
        transition: .2s;
        border-radius: 14px;
    }

    .slider:before {
        position: absolute;
        content: "";
        height: 10px;
        width: 10px;
        left: 2px;
        bottom: 2px;
        background-color: white;
        transition: .2s;
        border-radius: 50%;
    }

    input:checked + .slider {
        background-color: #8b5cf6;
    }

    input:checked + .slider:before {
        transform: translateX(10px);
    }

    .records-list {
        margin-left: 20px;
        border-left: 1px dashed rgba(255, 255, 255, 0.1);
        padding-left: 6px;
        display: flex;
        flex-direction: column;
        gap: 2px;
    }

    .record-item {
        display: flex;
        align-items: center;
        padding: 6px 8px;
        gap: 8px;
        border-radius: 4px;
        cursor: pointer;
        color: #94a3b8;
    }

    .record-item.active {
        background: rgba(139, 92, 246, 0.1);
        color: #c084fc;
        border: 1px solid rgba(139, 92, 246, 0.15);
    }

    .count-badge {
        font-size: 10px;
        background: rgba(255, 255, 255, 0.05);
        color: #64748b;
        padding: 1px 5px;
        border-radius: 10px;
        border: 1px solid rgba(255, 255, 255, 0.04);
    }

    .sidebar-footer {
        padding: 12px;
        border-top: 1px solid rgba(255, 255, 255, 0.05);
        display: flex;
        flex-direction: column;
        gap: 8px;
    }

    .add-btn-primary {
        background: linear-gradient(135deg, #7c3aed, #4f46e5);
        border: none;
        color: white;
        padding: 8px;
        border-radius: 8px;
        font-weight: 600;
        font-size: 13px;
        cursor: pointer;
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 8px;
        box-shadow: 0 4px 12px rgba(124, 58, 237, 0.3);
        transition: transform 0.2s, filter 0.2s;
    }

    .add-btn-primary:hover {
        transform: translateY(-1px);
        filter: brightness(1.1);
    }

    .add-btn-secondary {
        background: rgba(255, 255, 255, 0.04);
        border: 1px solid rgba(255, 255, 255, 0.08);
        color: #e2e8f0;
        padding: 8px;
        border-radius: 8px;
        font-size: 13px;
        cursor: pointer;
        display: flex;
        align-items: center;
        justify-content: center;
        gap: 8px;
        transition: background 0.2s;
    }

    .add-btn-secondary:hover {
        background: rgba(255, 255, 255, 0.08);
    }

    /* 主工作区 */
    .main-content {
        flex: 1;
        display: flex;
        flex-direction: column;
        height: 100%;
        background-color: #0d0f19;
    }

    .main-header {
        height: 60px;
        padding: 0 24px;
        display: flex;
        align-items: center;
        justify-content: space-between;
        border-bottom: 1px solid rgba(255, 255, 255, 0.06);
    }

    .header-info {
        display: flex;
        align-items: center;
        gap: 12px;
    }

    .header-info h2 {
        margin: 0;
        font-size: 18px;
        font-weight: 700;
        color: #f8fafc;
    }

    .breadcrumb-sep {
        color: #475569;
        font-weight: 300;
    }

    .active-subname {
        color: #a78bfa;
        font-size: 15px;
        font-weight: 500;
    }

    .header-actions {
        display: flex;
        align-items: center;
        gap: 16px;
    }

    .save-status {
        font-size: 12px;
        color: #64748b;
        display: flex;
        align-items: center;
        gap: 6px;
        opacity: 0;
        transition: opacity 0.2s;
    }

    .save-status.visible {
        opacity: 1;
    }

    .apply-button {
        background: linear-gradient(135deg, #9333ea, #06b6d4);
        border: none;
        color: white;
        padding: 8px 16px;
        border-radius: 8px;
        font-weight: 600;
        font-size: 13.5px;
        cursor: pointer;
        display: flex;
        align-items: center;
        gap: 8px;
        box-shadow: 0 0 12px rgba(147, 51, 234, 0.4);
        transition: transform 0.2s, box-shadow 0.2s;
    }

    .apply-button:hover {
        transform: translateY(-1px);
        box-shadow: 0 0 20px rgba(6, 182, 212, 0.6);
    }

    .apply-button:active {
        transform: translateY(0);
    }

    /* 加载中旋转动画 */
    .spinner {
        display: inline-block;
        width: 14px;
        height: 14px;
        border: 2px solid rgba(255,255,255,0.3);
        border-radius: 50%;
        border-top-color: white;
        animation: spin 1s ease-in-out infinite;
    }

    .spinner-small {
        display: inline-block;
        width: 10px;
        height: 10px;
        border: 1.5px solid rgba(255,255,255,0.2);
        border-radius: 50%;
        border-top-color: #8b5cf6;
        animation: spin 1s ease-in-out infinite;
    }

    @keyframes spin {
        to { transform: rotate(360deg); }
    }

    /* 内容主体 */
    .content-body {
        flex: 1;
        padding: 24px;
        overflow-y: auto;
        display: flex;
        flex-direction: column;
    }

    /* 空状态 */
    .empty-state {
        margin: auto;
        display: flex;
        flex-direction: column;
        align-items: center;
        color: #475569;
        max-width: 400px;
    }

    .empty-state h3 {
        color: #94a3b8;
        margin: 16px 0 8px 0;
        font-size: 16px;
    }

    .empty-state p {
        font-size: 13px;
        text-align: center;
        line-height: 1.5;
    }

    /* 目录概览 */
    .group-overview {
        display: flex;
        flex-direction: column;
        gap: 16px;
    }

    .overview-header {
        display: flex;
        align-items: center;
        gap: 12px;
    }

    .overview-header h3 {
        margin: 0;
        font-size: 16px;
        color: #f1f5f9;
    }

    .badge {
        font-size: 12px;
        background: rgba(139, 92, 246, 0.1);
        color: #a78bfa;
        padding: 2px 8px;
        border-radius: 6px;
        border: 1px solid rgba(139, 92, 246, 0.2);
    }

    .cards-grid {
        display: grid;
        grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
        gap: 16px;
    }

    .overview-card {
        background: rgba(255, 255, 255, 0.03);
        border: 1px solid rgba(255, 255, 255, 0.06);
        border-radius: 12px;
        padding: 16px;
        cursor: pointer;
        display: flex;
        flex-direction: column;
        gap: 12px;
        transition: transform 0.2s, border 0.2s, background 0.2s;
    }

    .overview-card:hover {
        background: rgba(255, 255, 255, 0.05);
        border-color: rgba(139, 92, 246, 0.4);
        transform: translateY(-2px);
    }

    .overview-card.disabled {
        opacity: 0.6;
    }

    .card-top {
        display: flex;
        justify-content: space-between;
        align-items: center;
    }

    .card-top h4 {
        margin: 0;
        font-size: 15px;
        color: #f1f5f9;
    }

    .entries-preview {
        display: flex;
        flex-direction: column;
        gap: 4px;
    }

    .preview-row {
        display: flex;
        justify-content: space-between;
        font-size: 12px;
        color: #94a3b8;
    }

    .preview-ip {
        font-family: monospace;
        color: #38bdf8;
    }

    .preview-host {
        font-weight: 500;
    }

    .entry-disabled {
        text-decoration: line-through;
        opacity: 0.5;
    }

    .preview-more {
        font-size: 11px;
        color: #64748b;
        margin-top: 4px;
        text-align: left;
    }

    .empty-preview {
        font-size: 12px;
        color: #475569;
        font-style: italic;
        text-align: left;
    }

    .add-card {
        border: 2px dashed rgba(255, 255, 255, 0.08);
        border-radius: 12px;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        min-height: 120px;
        cursor: pointer;
        color: #64748b;
        gap: 8px;
        transition: border 0.2s, color 0.2s;
    }

    .add-card:hover {
        border-color: rgba(139, 92, 246, 0.4);
        color: #a78bfa;
    }

    /* 编辑视图 */
    .editor-view {
        display: flex;
        flex-direction: column;
        height: 100%;
    }

    .editor-header {
        display: flex;
        justify-content: flex-end;
        margin-bottom: 12px;
    }

    .record-meta {
        font-size: 12px;
        color: #475569;
    }

    .table-container {
        flex: 1;
        overflow-y: auto;
        background: rgba(255, 255, 255, 0.02);
        border: 1px solid rgba(255, 255, 255, 0.06);
        border-radius: 8px;
        max-height: calc(100vh - 200px);
    }

    .hosts-table {
        width: 100%;
        border-collapse: collapse;
        text-align: left;
        font-size: 13.5px;
    }

    .hosts-table th, .hosts-table td {
        padding: 10px 12px;
        border-bottom: 1px solid rgba(255, 255, 255, 0.04);
    }

    .hosts-table th {
        background: rgba(255, 255, 255, 0.03);
        color: #94a3b8;
        font-weight: 600;
        position: sticky;
        top: 0;
        z-index: 10;
    }

    .hosts-table tr:hover {
        background: rgba(255, 255, 255, 0.01);
    }

    .hosts-table input[type="text"] {
        width: 100%;
        background: transparent;
        border: 1px solid transparent;
        color: #f1f5f9;
        font-size: 13.5px;
        padding: 4px 6px;
        border-radius: 4px;
        box-sizing: border-box;
        outline: none;
        transition: border 0.2s, background 0.2s;
    }

    .hosts-table input[type="text"]:focus {
        background: rgba(255, 255, 255, 0.03);
        border-color: rgba(139, 92, 246, 0.3);
    }

    .hosts-table input[type="text"].input-error {
        border-color: rgba(239, 68, 68, 0.6) !important;
        background: rgba(239, 68, 68, 0.06);
    }

    .row-disabled input[type="text"] {
        color: #475569;
        text-decoration: line-through;
    }

    .action-delete {
        background: transparent;
        border: none;
        color: #475569;
        cursor: pointer;
        padding: 4px;
        border-radius: 4px;
        transition: color 0.2s, background 0.2s;
    }

    .action-delete:hover {
        color: #ef4444;
        background: rgba(239, 68, 68, 0.1);
    }

    .empty-table-msg {
        text-align: center;
        color: #475569;
        font-style: italic;
        padding: 40px 0;
    }

    .editor-actions-row {
        margin-top: 16px;
        display: flex;
        gap: 12px;
    }

    .control-btn {
        border: none;
        padding: 8px 16px;
        border-radius: 6px;
        font-size: 13px;
        font-weight: 500;
        cursor: pointer;
        display: flex;
        align-items: center;
        gap: 6px;
        transition: filter 0.2s, background 0.2s;
    }

    .control-btn:hover {
        filter: brightness(1.1);
    }

    .control-btn.primary {
        background: #8b5cf6;
        color: white;
    }

    .control-btn.secondary {
        background: rgba(255, 255, 255, 0.05);
        color: #f1f5f9;
        border: 1px solid rgba(255, 255, 255, 0.08);
    }

    .control-btn.warning {
        background: rgba(245, 158, 11, 0.15);
        color: #f59e0b;
        border: 1px solid rgba(245, 158, 11, 0.2);
    }

    /* 底部状态栏 */
    .status-bar {
        height: 32px;
        padding: 0 16px;
        border-top: 1px solid rgba(255, 255, 255, 0.05);
        display: flex;
        align-items: center;
        justify-content: space-between;
        font-size: 12px;
        color: #64748b;
        background: rgba(15, 18, 29, 0.95);
    }

    .status-sep {
        color: #334155;
    }

    .status-left {
        display: flex;
        align-items: center;
        gap: 8px;
    }

    .backup-trigger-btn {
        background: rgba(255, 255, 255, 0.04);
        border: 1px solid rgba(255, 255, 255, 0.08);
        color: #94a3b8;
        padding: 3px 8px;
        border-radius: 4px;
        cursor: pointer;
        display: flex;
        align-items: center;
        gap: 4px;
        transition: background 0.2s;
    }

    .backup-trigger-btn:hover {
        background: rgba(255, 255, 255, 0.08);
        color: #f1f5f9;
    }

    .privilege-indicator {
        display: flex;
        align-items: center;
        gap: 6px;
    }

    .indicator-dot {
        width: 6px;
        height: 6px;
        border-radius: 50%;
    }

    .privilege-indicator.elevated .indicator-dot {
        background-color: #10b981;
        box-shadow: 0 0 6px #10b981;
    }

    .privilege-indicator.unelevated .indicator-dot {
        background-color: #f59e0b;
        box-shadow: 0 0 6px #f59e0b;
        animation: pulse 1.5s infinite;
    }

    @keyframes pulse {
        0% { opacity: 0.4; }
        50% { opacity: 1; }
        100% { opacity: 0.4; }
    }

    /* Toast 提示 */
    .toast-message {
        position: fixed;
        bottom: 48px;
        right: 24px;
        padding: 10px 16px;
        border-radius: 8px;
        color: white;
        font-size: 13.5px;
        display: flex;
        align-items: center;
        gap: 8px;
        box-shadow: 0 4px 16px rgba(0, 0, 0, 0.3);
        z-index: 999;
        animation: slideIn 0.2s cubic-bezier(0.16, 1, 0.3, 1);
    }

    .toast-message.success {
        background: #10b981;
        border: 1px solid rgba(255,255,255,0.1);
    }

    .toast-message.error {
        background: #ef4444;
        border: 1px solid rgba(255,255,255,0.1);
    }

    .toast-message.warning {
        background: #f59e0b;
        border: 1px solid rgba(255,255,255,0.1);
    }

    @keyframes slideIn {
        from { transform: translateY(20px); opacity: 0; }
        to { transform: translateY(0); opacity: 1; }
    }

    /* 弹窗遮罩 */
    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background: rgba(5, 6, 10, 0.7);
        backdrop-filter: blur(8px);
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 100;
        animation: fadeIn 0.2s ease;
    }

    @keyframes fadeIn {
        from { opacity: 0; }
        to { opacity: 1; }
    }

    .modal-card {
        background: #181c2b;
        border: 1px solid rgba(255, 255, 255, 0.08);
        border-radius: 12px;
        width: 440px;
        box-shadow: 0 20px 25px -5px rgba(0, 0, 0, 0.5);
        display: flex;
        flex-direction: column;
        animation: scaleUp 0.2s cubic-bezier(0.16, 1, 0.3, 1);
    }

    .modal-card.backup-modal {
        width: 520px;
    }

    @keyframes scaleUp {
        from { transform: scale(0.95); }
        to { transform: scale(1); }
    }

    .modal-header {
        padding: 16px 20px;
        display: flex;
        justify-content: space-between;
        align-items: center;
        border-bottom: 1px solid rgba(255, 255, 255, 0.05);
    }

    .modal-header h3 {
        margin: 0;
        font-size: 15.5px;
        color: #f1f5f9;
        font-weight: 600;
    }

    .close-btn {
        background: transparent;
        border: none;
        color: #64748b;
        font-size: 20px;
        cursor: pointer;
    }

    .close-btn:hover {
        color: #f1f5f9;
    }

    .modal-body {
        padding: 20px;
    }

    .modal-subtitle {
        font-size: 12px;
        color: #64748b;
        margin: 0 0 16px 0;
        line-height: 1.4;
        text-align: left;
    }

    .modal-input {
        width: 100%;
        background: rgba(255, 255, 255, 0.03);
        border: 1px solid rgba(255, 255, 255, 0.08);
        border-radius: 6px;
        padding: 8px 12px;
        color: white;
        font-size: 14px;
        outline: none;
        box-sizing: border-box;
    }

    .modal-input:focus {
        border-color: #8b5cf6;
    }

    .import-textarea {
        width: 100%;
        background: rgba(255, 255, 255, 0.03);
        border: 1px solid rgba(255, 255, 255, 0.08);
        border-radius: 6px;
        padding: 10px;
        color: #38bdf8;
        font-family: monospace;
        font-size: 12.5px;
        outline: none;
        box-sizing: border-box;
        resize: vertical;
    }

    .import-textarea:focus {
        border-color: #8b5cf6;
    }

    .modal-footer {
        padding: 12px 20px;
        border-top: 1px solid rgba(255, 255, 255, 0.05);
        display: flex;
        justify-content: flex-end;
        gap: 12px;
    }

    .modal-btn {
        border: none;
        padding: 7px 16px;
        border-radius: 6px;
        font-size: 13px;
        font-weight: 500;
        cursor: pointer;
    }

    .modal-btn.primary {
        background: #8b5cf6;
        color: white;
    }

    .modal-btn.secondary {
        background: rgba(255, 255, 255, 0.05);
        color: #94a3b8;
        border: 1px solid rgba(255, 255, 255, 0.08);
    }

    /* 备份列表样式 */
    .backups-list {
        max-height: 320px;
        overflow-y: auto;
        display: flex;
        flex-direction: column;
        gap: 8px;
    }

    .backup-row-item {
        background: rgba(255, 255, 255, 0.02);
        border: 1px solid rgba(255, 255, 255, 0.04);
        padding: 10px 14px;
        border-radius: 8px;
        display: flex;
        align-items: center;
        justify-content: space-between;
    }

    .backup-row-item:hover {
        background: rgba(255, 255, 255, 0.04);
    }

    .backup-meta {
        display: flex;
        flex-direction: column;
        gap: 2px;
        text-align: left;
    }

    .backup-time {
        font-size: 13px;
        color: #f1f5f9;
        font-weight: 500;
    }

    .backup-size {
        font-size: 11px;
        color: #64748b;
    }

    .restore-btn {
        background: rgba(139, 92, 246, 0.1);
        border: 1px solid rgba(139, 92, 246, 0.2);
        color: #c084fc;
        padding: 5px 10px;
        border-radius: 6px;
        font-size: 11.5px;
        cursor: pointer;
        display: flex;
        align-items: center;
        gap: 6px;
        transition: background 0.2s, border 0.2s;
    }

    .restore-btn:hover {
        background: #8b5cf6;
        color: white;
        border-color: #8b5cf6;
    }

    .empty-backups {
        color: #475569;
        font-style: italic;
        text-align: center;
        padding: 40px 0;
        font-size: 13px;
    }
</style>
