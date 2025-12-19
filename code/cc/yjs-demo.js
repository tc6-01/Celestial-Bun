/**
 * Yjs CRDT 演示
 * 
 * Yjs 是一个高性能的 CRDT 库，专门用于构建协作应用
 * 支持文本、数组、映射等多种数据类型
 * 
 * 安装: npm install yjs
 */

const Y = require('yjs');

console.log('=== Yjs CRDT 演示 ===\n');

// ============================================================
// 示例 1: 基本的文本协作
// ============================================================
console.log('【示例 1】基本文本协作\n');

// 创建两个独立的文档，模拟两个用户
const doc1 = new Y.Doc();
const doc2 = new Y.Doc();

// 获取共享文本类型
const text1 = doc1.getText('shared-text');
const text2 = doc2.getText('shared-text');

// 用户1 插入文本
text1.insert(0, 'Hello');
console.log('用户1 插入 "Hello"');
console.log('文档1内容:', text1.toString());

// 同步文档：将 doc1 的更新应用到 doc2
const update1 = Y.encodeStateAsUpdate(doc1);
Y.applyUpdate(doc2, update1);
console.log('同步后文档2内容:', text2.toString());

// 用户2 在末尾添加文本
text2.insert(5, ' World');
console.log('\n用户2 插入 " World"');
console.log('文档2内容:', text2.toString());

// 将 doc2 的更新同步回 doc1
const update2 = Y.encodeStateAsUpdate(doc2);
Y.applyUpdate(doc1, update2);
console.log('同步后文档1内容:', text1.toString());

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 2: 并发编辑与冲突解决
// ============================================================
console.log('【示例 2】并发编辑与冲突解决\n');

const docA = new Y.Doc();
const docB = new Y.Doc();

const textA = docA.getText('concurrent-text');
const textB = docB.getText('concurrent-text');

// 初始化相同的内容
textA.insert(0, 'CRDT');
const initUpdate = Y.encodeStateAsUpdate(docA);
Y.applyUpdate(docB, initUpdate);

console.log('初始内容:', textA.toString());

// 用户A 和 用户B 同时编辑（离线状态）
textA.insert(4, ' is awesome');  // docA: "CRDT is awesome"
textB.insert(0, 'Yjs ');          // docB: "Yjs CRDT"

console.log('\n离线编辑后:');
console.log('文档A:', textA.toString());
console.log('文档B:', textB.toString());

// 现在同步两个文档
const updateA = Y.encodeStateAsUpdate(docA);
const updateB = Y.encodeStateAsUpdate(docB);

Y.applyUpdate(docB, updateA);
Y.applyUpdate(docA, updateB);

console.log('\n同步后（冲突自动解决）:');
console.log('文档A:', textA.toString());
console.log('文档B:', textB.toString());

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 3: 使用 Y.Map（类似 JSON 对象）
// ============================================================
console.log('【示例 3】Y.Map 共享对象\n');

const doc3 = new Y.Doc();
const doc4 = new Y.Doc();

const map1 = doc3.getMap('user-data');
const map2 = doc4.getMap('user-data');

// 用户1 设置数据
map1.set('name', '张三');
map1.set('age', 25);
map1.set('city', '北京');

console.log('用户1 设置数据:');
console.log('  name:', map1.get('name'));
console.log('  age:', map1.get('age'));
console.log('  city:', map1.get('city'));

// 同步到文档2
Y.applyUpdate(doc4, Y.encodeStateAsUpdate(doc3));

// 用户2 修改年龄
map2.set('age', 26);
console.log('\n用户2 修改 age 为 26');

// 同步回文档1
Y.applyUpdate(doc3, Y.encodeStateAsUpdate(doc4));

console.log('\n同步后的数据:');
console.log('  name:', map1.get('name'));
console.log('  age:', map1.get('age'));
console.log('  city:', map1.get('city'));

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 4: 使用 Y.Array（共享数组）
// ============================================================
console.log('【示例 4】Y.Array 共享数组\n');

const doc5 = new Y.Doc();
const doc6 = new Y.Doc();

const array1 = doc5.getArray('todo-list');
const array2 = doc6.getArray('todo-list');

// 用户1 添加待办事项
array1.push(['学习 CRDT']);
array1.push(['理解 Yjs']);

console.log('用户1 添加待办事项:');
array1.forEach((item, index) => {
  console.log(`  ${index + 1}. ${item}`);
});

// 同步
Y.applyUpdate(doc6, Y.encodeStateAsUpdate(doc5));

// 用户2 添加新的待办
array2.push(['实践项目']);

console.log('\n用户2 添加待办事项');

// 同步
Y.applyUpdate(doc5, Y.encodeStateAsUpdate(doc6));

console.log('\n同步后的待办列表:');
array1.forEach((item, index) => {
  console.log(`  ${index + 1}. ${item}`);
});

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 5: 观察变化（事件监听）
// ============================================================
console.log('【示例 5】观察变化事件\n');

const doc7 = new Y.Doc();
const observedText = doc7.getText('observed');

// 监听文本变化
observedText.observe(event => {
  console.log('文本发生变化！');
  event.changes.delta.forEach(change => {
    if (change.insert) {
      console.log(`  插入: "${change.insert}"`);
    }
    if (change.delete) {
      console.log(`  删除: ${change.delete} 个字符`);
    }
    if (change.retain) {
      console.log(`  保留: ${change.retain} 个字符`);
    }
  });
});

// 触发变化
observedText.insert(0, 'Hello');
observedText.insert(5, ' Yjs');
observedText.delete(0, 5);  // 删除 "Hello"

console.log('\n最终内容:', observedText.toString());

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 6: 撤销/重做功能
// ============================================================
console.log('【示例 6】撤销/重做\n');

const Y_UndoManager = require('yjs').UndoManager;

const doc8 = new Y.Doc();
const undoText = doc8.getText('undo-text');

// 创建 UndoManager
const undoManager = new Y_UndoManager(undoText);

// 执行一些操作
undoText.insert(0, 'First');
console.log('操作1:', undoText.toString());

undoText.insert(5, ' Second');
console.log('操作2:', undoText.toString());

undoText.insert(12, ' Third');
console.log('操作3:', undoText.toString());

// 撤销
undoManager.undo();
console.log('\n撤销一次:', undoText.toString());

undoManager.undo();
console.log('撤销两次:', undoText.toString());

// 重做
undoManager.redo();
console.log('\n重做一次:', undoText.toString());

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 7: 嵌套数据结构
// ============================================================
console.log('【示例 7】嵌套数据结构\n');

const doc9 = new Y.Doc();
const rootMap = doc9.getMap('root');

// 创建嵌套结构：用户信息包含地址数组
const user = new Y.Map();
user.set('name', '李四');
user.set('email', 'lisi@example.com');

const addresses = new Y.Array();
addresses.push([{ street: '长安街', city: '北京' }]);
addresses.push([{ street: '南京路', city: '上海' }]);

user.set('addresses', addresses);
rootMap.set('user', user);

console.log('嵌套数据结构:');
console.log('用户名:', rootMap.get('user').get('name'));
console.log('邮箱:', rootMap.get('user').get('email'));
console.log('地址列表:');
rootMap.get('user').get('addresses').forEach((addr, idx) => {
  console.log(`  ${idx + 1}. ${addr.street}, ${addr.city}`);
});

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 8: 增量更新与状态向量
// ============================================================
console.log('【示例 8】增量更新\n');

const docX = new Y.Doc();
const docY = new Y.Doc();

const textX = docX.getText('incremental');
const textY = docY.getText('incremental');

// 第一次更新
textX.insert(0, 'Hello');
const update_v1 = Y.encodeStateAsUpdate(docX);
Y.applyUpdate(docY, update_v1);

console.log('第一次同步:', textY.toString());

// 获取 docY 的状态向量（它知道的版本）
const stateVector = Y.encodeStateVector(docY);

// docX 继续修改
textX.insert(5, ' World');
textX.insert(11, '!');

// 只获取 docY 不知道的增量更新
const incrementalUpdate = Y.encodeStateAsUpdate(docX, stateVector);

console.log('\n增量更新大小:', incrementalUpdate.length, 'bytes');

// 应用增量更新
Y.applyUpdate(docY, incrementalUpdate);

console.log('增量同步后:', textY.toString());

console.log('\n' + '='.repeat(60) + '\n');

console.log('演示完成！\n');
console.log('关键概念总结:');
console.log('1. Yjs 文档 (Y.Doc) - 独立的 CRDT 文档实例');
console.log('2. 共享类型 - Y.Text, Y.Map, Y.Array 等');
console.log('3. 编码/应用更新 - encodeStateAsUpdate / applyUpdate');
console.log('4. 状态向量 - 用于高效的增量同步');
console.log('5. 事件观察 - observe() 监听变化');
console.log('6. 撤销管理 - UndoManager 支持撤销/重做');
console.log('7. 自动冲突解决 - CRDT 算法保证最终一致性');

