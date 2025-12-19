/**
 * Loro CRDT 演示
 * 
 * Loro 是一个新一代的 CRDT 库，用 Rust 编写，性能极高
 * 支持富文本、列表、映射、树等多种数据结构
 * 
 * 安装: npm install loro-crdt
 */

const { LoroDoc, LoroList, LoroMap, LoroText } = require('loro-crdt');

console.log('=== Loro CRDT 演示 ===\n');

// ============================================================
// 示例 1: 基本文本编辑
// ============================================================
console.log('【示例 1】基本文本编辑\n');

// 创建两个文档
const doc1 = new LoroDoc();
const doc2 = new LoroDoc();

// 获取文本容器
const text1 = doc1.getText('article');
const text2 = doc2.getText('article');

// 用户1 插入文本
text1.insert(0, 'Loro is a CRDT library');
console.log('用户1 插入文本:', text1.toString());

// 导出并应用更新
const update1 = doc1.export({mode: 'update'});
doc2.import(update1);

console.log('同步后文档2:', text2.toString());

// 用户2 追加文本
text2.insert(text2.length, ' written in Rust!');
console.log('\n用户2 追加文本:', text2.toString());

// 同步回文档1
const update2 = doc2.export({mode: 'update'});
doc1.import(update2);

console.log('同步后文档1:', text1.toString());

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 2: 并发编辑
// ============================================================
console.log('【示例 2】并发编辑与自动合并\n');

const docA = new LoroDoc();
const docB = new LoroDoc();

docA.setPeerId(1);
docB.setPeerId(2);

const textA = docA.getText('content');
const textB = docB.getText('content');

// 初始化
textA.insert(0, 'CRDT');
docB.import(docA.export({mode: 'update'}));

console.log('初始内容:', textA.toString());

// 并发编辑（模拟离线）
textA.insert(0, 'Loro ');     // "Loro CRDT"
textB.insert(textB.length, ' rocks!');  // "CRDT rocks!"

console.log('\n离线编辑:');
console.log('文档A:', textA.toString());
console.log('文档B:', textB.toString());

// 同步
docB.import(docA.export({mode: 'update'}));
docA.import(docB.export({mode: 'update'}));

console.log('\n自动合并后:');
console.log('文档A:', textA.toString());
console.log('文档B:', textB.toString());

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 3: LoroMap（键值对） 
// ============================================================
console.log('【示例 3】LoroMap 键值对操作\n');

const doc3 = new LoroDoc();
const map = doc3.getMap('settings');

// 设置值
map.set('theme', 'dark');
map.set('fontSize', 14);
map.set('language', 'zh-CN');

console.log('设置配置:');
console.log('  theme:', map.get('theme'));
console.log('  fontSize:', map.get('fontSize'));
console.log('  language:', map.get('language'));

// 修改值
map.set('fontSize', 16);
console.log('\n修改字体大小为 16');
console.log('  新的 fontSize:', map.get('fontSize'));

// 获取所有键
const keys = map.keys();
console.log('\n所有配置项:', keys);

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 4: LoroList（列表操作）
// ============================================================
console.log('【示例 4】LoroList 列表操作\n');

const doc4 = new LoroDoc();
const list = doc4.getList('tasks');

// 添加元素
list.insert(0, 'Task 1');
list.insert(1, 'Task 2');
list.insert(2, 'Task 3');

console.log('添加任务:');
for (let i = 0; i < list.length; i++) {
  console.log(`  ${i + 1}. ${list.get(i)}`);
}

// 删除元素
list.delete(1, 1);  // 删除索引1的元素
console.log('\n删除 Task 2 后:');
for (let i = 0; i < list.length; i++) {
  console.log(`  ${i + 1}. ${list.get(i)}`);
}

// 插入到中间
list.insert(1, 'New Task');
console.log('\n插入新任务后:');
for (let i = 0; i < list.length; i++) {
  console.log(`  ${i + 1}. ${list.get(i)}`);
}

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 5: 嵌套容器
// ============================================================
console.log('【示例 5】嵌套容器结构\n');

const doc5 = new LoroDoc();
const rootMap = doc5.getMap('data');

// 创建嵌套的 Map
const userMap = rootMap.setContainer('user', new LoroMap());
userMap.set('name', '王五');
userMap.set('age', 28);

// 创建嵌套的 List
const hobbiesList = rootMap.setContainer('hobbies', new LoroList());
hobbiesList.insert(0, '阅读');
hobbiesList.insert(1, '编程');
hobbiesList.insert(2, '跑步');

console.log('用户信息:');
console.log('  姓名:', userMap.get('name'));
console.log('  年龄:', userMap.get('age'));

console.log('\n爱好:');
for (let i = 0; i < hobbiesList.length; i++) {
  console.log(`  ${i + 1}. ${hobbiesList.get(i)}`);
}

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 6: 版本和时间旅行
// ============================================================
console.log('【示例 6】版本管理与时间旅行\n');

const doc6 = new LoroDoc();
const text6 = doc6.getText('story');

// 记录不同版本
text6.insert(0, 'Once upon a time');
const version1 = doc6.oplogVersion();
console.log('版本1:', text6.toString());

text6.insert(text6.length, ', there was a kingdom');
const version2 = doc6.oplogVersion();
console.log('版本2:', text6.toString());

text6.insert(text6.length, ' ruled by a wise king.');
const version3 = doc6.oplogVersion();
console.log('版本3:', text6.toString());

// 回到版本1
doc6.checkout(version1);
console.log('\n回到版本1:', text6.toString());

// 回到版本2
doc6.checkout(version2);
console.log('回到版本2:', text6.toString());

// 回到最新版本
doc6.checkoutToLatest();
console.log('回到最新版本:', text6.toString());

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 7: 事件订阅
// ============================================================
console.log('【示例 7】事件订阅\n');

const doc7 = new LoroDoc();
const text7 = doc7.getText('watched');

// 订阅变化事件
doc7.subscribe((event) => {
  console.log('检测到变化:');
  console.log('  事件类型:', event.events ? '本地修改' : '远程同步');
  if (event.events) {
    event.events.forEach((e) => {
      console.log('  容器路径:', e.path);
      console.log('  变更数量:', e.diff.length);
    });
  }
});

// 触发变化
text7.insert(0, 'Hello');
console.log('\n当前内容:', text7.toString());

text7.insert(5, ' Loro');
console.log('当前内容:', text7.toString());

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 8: 快照与导出
// ============================================================
console.log('【示例 8】快照与导出\n');

const doc8 = new LoroDoc();
const map8 = doc8.getMap('config');

map8.set('version', '1.0.0');
map8.set('name', 'MyApp');
map8.set('enabled', true);

// 导出为 JSON
const snapshot = doc8.exportJsonUpdates();
console.log('导出快照（前50字符）:', 
  JSON.stringify(snapshot).substring(0, 50) + '...');

// 创建新文档并导入
const doc9 = new LoroDoc();
doc9.import(doc8.export({mode: 'update'}));

const map9 = doc9.getMap('config');
console.log('\n导入到新文档:');
console.log('  version:', map9.get('version'));
console.log('  name:', map9.get('name'));
console.log('  enabled:', map9.get('enabled'));

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 9: 三方合并场景
// ============================================================
console.log('【示例 9】三方协作场景\n');

const alice = new LoroDoc();
const bob = new LoroDoc();
const charlie = new LoroDoc();

alice.setPeerId(1);
bob.setPeerId(2);
charlie.setPeerId(3);

const aliceText = alice.getText('doc');
const bobText = bob.getText('doc');
const charlieText = charlie.getText('doc');

// Alice 初始化文档
aliceText.insert(0, 'Collaborative editing');

// 同步给 Bob 和 Charlie
bob.import(alice.export({mode: 'update'}));
charlie.import(alice.export({mode: 'update'}));

console.log('初始内容:', aliceText.toString());

// 三人同时编辑（离线）
aliceText.insert(0, 'Awesome ');          // "Awesome Collaborative editing"
bobText.insert(bobText.length, ' demo');  // "Collaborative editing demo"
charlieText.insert(13, ' real-time');     // "Collaborative real-time editing"

console.log('\n离线编辑:');
console.log('Alice:', aliceText.toString());
console.log('Bob:', bobText.toString());
console.log('Charlie:', charlieText.toString());

// 同步所有变更
alice.import(bob.export({mode: 'update'}));
alice.import(charlie.export({mode: 'update'}));
bob.import(alice.export({mode: 'update'}));
charlie.import(alice.export({mode: 'update'}));

console.log('\n全部同步后:');
console.log('Alice:', aliceText.toString());
console.log('Bob:', bobText.toString());
console.log('Charlie:', charlieText.toString());

console.log('\n' + '='.repeat(60) + '\n');

// ============================================================
// 示例 10: 性能展示 - 批量操作
// ============================================================
console.log('【示例 10】批量操作性能\n');

const doc10 = new LoroDoc();
const list10 = doc10.getList('items');

console.log('执行 1000 次插入操作...');
const startTime = Date.now();

for (let i = 0; i < 1000; i++) {
  list10.insert(i, `Item ${i}`);
}

const endTime = Date.now();
const duration = endTime - startTime;

console.log(`完成！用时: ${duration}ms`);
console.log(`平均每次操作: ${(duration / 1000).toFixed(3)}ms`);
console.log(`列表长度: ${list10.length}`);
console.log(`前5项: ${list10.get(0)}, ${list10.get(1)}, ${list10.get(2)}, ${list10.get(3)}, ${list10.get(4)}`);

// 导出大小
const export10 = doc10.export({mode: 'update'});
console.log(`\n导出数据大小: ${export10.length} bytes`);

console.log('\n' + '='.repeat(60) + '\n');

console.log('演示完成！\n');
console.log('Loro 关键特性:');
console.log('1. 高性能 - Rust 实现，比纯 JS 实现快很多');
console.log('2. 时间旅行 - checkout() 可以回到任意版本');
console.log('3. 丰富的数据类型 - Text, Map, List, Tree 等');
console.log('4. 事件系统 - subscribe() 监听所有变化');
console.log('5. Peer ID - 每个客户端有唯一标识');
console.log('6. 增量同步 - export() 支持高效同步');
console.log('7. 嵌套容器 - 支持复杂的数据结构');
console.log('8. 快照功能 - 导出/导入整个文档状态');

