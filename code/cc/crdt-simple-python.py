"""
简单的 CRDT 实现 - Python 版本

这是一个教学用的 CRDT 实现，展示了 CRDT 的核心概念
包括：G-Counter (增长计数器) 和 LWW-Element-Set (最后写入胜出集合)

注意：这是简化版本，用于理解原理。生产环境请使用 Yjs 或 Loro
"""

import time
from typing import Dict, Any, Set, Tuple
from dataclasses import dataclass, field
from copy import deepcopy


print("=== Python CRDT 演示 ===\n")
print("这是一个教学实现，帮助理解 CRDT 的基本原理\n")


# ============================================================
# 实现 1: G-Counter (Grow-only Counter)
# ============================================================
print("【实现 1】G-Counter - 只增长计数器\n")
print("每个节点维护自己的计数，合并时取所有节点的最大值\n")


class GCounter:
    """
    G-Counter: Grow-only Counter
    一个只能增长的分布式计数器
    """
    
    def __init__(self, node_id: str):
        self.node_id = node_id
        self.counts: Dict[str, int] = {}
    
    def increment(self, value: int = 1):
        """增加计数器"""
        if self.node_id not in self.counts:
            self.counts[self.node_id] = 0
        self.counts[self.node_id] += value
    
    def value(self) -> int:
        """获取计数器的值（所有节点的总和）"""
        return sum(self.counts.values())
    
    def merge(self, other: 'GCounter'):
        """合并另一个计数器的状态"""
        for node_id, count in other.counts.items():
            if node_id not in self.counts:
                self.counts[node_id] = count
            else:
                # 取最大值（因为计数只能增长）
                self.counts[node_id] = max(self.counts[node_id], count)
    
    def __repr__(self):
        return f"GCounter(node={self.node_id}, value={self.value()}, counts={self.counts})"


# 演示 G-Counter
counter_a = GCounter("node-A")
counter_b = GCounter("node-B")

print("节点 A 增加 5")
counter_a.increment(5)
print(f"  计数器 A: {counter_a.value()}")

print("\n节点 B 增加 3")
counter_b.increment(3)
print(f"  计数器 B: {counter_b.value()}")

print("\n合并两个计数器:")
counter_a.merge(counter_b)
counter_b.merge(counter_a)
print(f"  计数器 A: {counter_a.value()}")
print(f"  计数器 B: {counter_b.value()}")

print("\n节点 A 再增加 2")
counter_a.increment(2)
print(f"  计数器 A: {counter_a.value()}")

print("\n同步到节点 B:")
counter_b.merge(counter_a)
print(f"  计数器 B: {counter_b.value()}")

print("\n" + "=" * 60 + "\n")


# ============================================================
# 实现 2: PN-Counter (正负计数器)
# ============================================================
print("【实现 2】PN-Counter - 可增可减的计数器\n")
print("使用两个 G-Counter，一个记录增加，一个记录减少\n")


class PNCounter:
    """
    PN-Counter: Positive-Negative Counter
    可以增加和减少的分布式计数器
    """
    
    def __init__(self, node_id: str):
        self.node_id = node_id
        self.increments = GCounter(node_id)
        self.decrements = GCounter(node_id)
    
    def increment(self, value: int = 1):
        """增加计数"""
        self.increments.increment(value)
    
    def decrement(self, value: int = 1):
        """减少计数"""
        self.decrements.increment(value)
    
    def value(self) -> int:
        """获取当前值"""
        return self.increments.value() - self.decrements.value()
    
    def merge(self, other: 'PNCounter'):
        """合并另一个计数器"""
        self.increments.merge(other.increments)
        self.decrements.merge(other.decrements)
    
    def __repr__(self):
        return f"PNCounter(node={self.node_id}, value={self.value()})"


# 演示 PN-Counter
pn_counter_a = PNCounter("node-A")
pn_counter_b = PNCounter("node-B")

print("节点 A: +10")
pn_counter_a.increment(10)
print(f"  值: {pn_counter_a.value()}")

print("\n节点 B: +5")
pn_counter_b.increment(5)
print(f"  值: {pn_counter_b.value()}")

print("\n合并:")
pn_counter_a.merge(pn_counter_b)
pn_counter_b.merge(pn_counter_a)
print(f"  节点 A 值: {pn_counter_a.value()}")
print(f"  节点 B 值: {pn_counter_b.value()}")

print("\n节点 A: -3")
pn_counter_a.decrement(3)
print(f"  值: {pn_counter_a.value()}")

print("\n同步到节点 B:")
pn_counter_b.merge(pn_counter_a)
print(f"  节点 B 值: {pn_counter_b.value()}")

print("\n" + "=" * 60 + "\n")


# ============================================================
# 实现 3: LWW-Element-Set (Last-Write-Wins Set)
# ============================================================
print("【实现 3】LWW-Element-Set - 最后写入胜出集合\n")
print("每个元素记录添加和删除的时间戳，最新操作生效\n")


@dataclass
class LWWElement:
    """LWW 元素，记录添加和删除的时间戳"""
    add_timestamp: float = 0.0
    remove_timestamp: float = 0.0


class LWWSet:
    """
    Last-Write-Wins Element Set
    使用时间戳解决冲突的集合
    """
    
    def __init__(self, node_id: str):
        self.node_id = node_id
        self.elements: Dict[Any, LWWElement] = {}
    
    def add(self, element: Any, timestamp: float = None):
        """添加元素"""
        if timestamp is None:
            timestamp = time.time()
        
        if element not in self.elements:
            self.elements[element] = LWWElement()
        
        # 更新添加时间戳
        if timestamp > self.elements[element].add_timestamp:
            self.elements[element].add_timestamp = timestamp
    
    def remove(self, element: Any, timestamp: float = None):
        """删除元素"""
        if timestamp is None:
            timestamp = time.time()
        
        if element not in self.elements:
            self.elements[element] = LWWElement()
        
        # 更新删除时间戳
        if timestamp > self.elements[element].remove_timestamp:
            self.elements[element].remove_timestamp = timestamp
    
    def contains(self, element: Any) -> bool:
        """检查元素是否在集合中"""
        if element not in self.elements:
            return False
        
        elem = self.elements[element]
        # 如果添加时间戳大于删除时间戳，则元素存在
        return elem.add_timestamp > elem.remove_timestamp
    
    def get_elements(self) -> Set[Any]:
        """获取集合中的所有元素"""
        return {elem for elem in self.elements if self.contains(elem)}
    
    def merge(self, other: 'LWWSet'):
        """合并另一个集合"""
        for element, other_elem in other.elements.items():
            if element not in self.elements:
                self.elements[element] = LWWElement()
            
            elem = self.elements[element]
            # 取最大的时间戳
            elem.add_timestamp = max(elem.add_timestamp, other_elem.add_timestamp)
            elem.remove_timestamp = max(elem.remove_timestamp, other_elem.remove_timestamp)
    
    def __repr__(self):
        return f"LWWSet(node={self.node_id}, elements={self.get_elements()})"


# 演示 LWW-Set
set_a = LWWSet("node-A")
set_b = LWWSet("node-B")

print("节点 A 添加元素: apple, banana")
set_a.add("apple", timestamp=1.0)
set_a.add("banana", timestamp=2.0)
print(f"  集合 A: {set_a.get_elements()}")

print("\n节点 B 添加元素: banana, cherry")
set_b.add("banana", timestamp=1.5)
set_b.add("cherry", timestamp=3.0)
print(f"  集合 B: {set_b.get_elements()}")

print("\n合并两个集合:")
set_a.merge(set_b)
set_b.merge(set_a)
print(f"  集合 A: {set_a.get_elements()}")
print(f"  集合 B: {set_b.get_elements()}")

print("\n节点 A 删除 banana (时间戳 4.0):")
set_a.remove("banana", timestamp=4.0)
print(f"  集合 A: {set_a.get_elements()}")

print("\n节点 B 添加 banana (时间戳 3.5，早于删除):")
set_b.add("banana", timestamp=3.5)
print(f"  集合 B: {set_b.get_elements()}")

print("\n同步:")
set_a.merge(set_b)
set_b.merge(set_a)
print(f"  集合 A: {set_a.get_elements()}")
print(f"  集合 B: {set_b.get_elements()}")
print("  (banana 被删除，因为删除时间戳 4.0 > 添加时间戳 3.5)")

print("\n" + "=" * 60 + "\n")


# ============================================================
# 实现 4: 简单的协作文本编辑 (简化版)
# ============================================================
print("【实现 4】简化的协作文本编辑\n")
print("这是一个非常简化的实现，展示基本概念\n")


@dataclass
class Operation:
    """文本操作"""
    node_id: str
    timestamp: float
    position: int
    op_type: str  # 'insert' or 'delete'
    content: str = ""
    
    def __repr__(self):
        if self.op_type == 'insert':
            return f"Insert('{self.content}' at {self.position})"
        else:
            return f"Delete(at {self.position})"


class SimpleText:
    """
    简化的 CRDT 文本编辑器
    注意：这是教学实现，真实的 CRDT 文本算法更复杂
    """
    
    def __init__(self, node_id: str):
        self.node_id = node_id
        self.content = ""
        self.operations: list[Operation] = []
    
    def insert(self, position: int, text: str):
        """在指定位置插入文本"""
        timestamp = time.time()
        op = Operation(
            node_id=self.node_id,
            timestamp=timestamp,
            position=position,
            op_type='insert',
            content=text
        )
        self.operations.append(op)
        self._apply_operation(op)
    
    def delete(self, position: int, length: int = 1):
        """删除指定位置的文本"""
        timestamp = time.time()
        for _ in range(length):
            op = Operation(
                node_id=self.node_id,
                timestamp=timestamp,
                position=position,
                op_type='delete'
            )
            self.operations.append(op)
            self._apply_operation(op)
    
    def _apply_operation(self, op: Operation):
        """应用操作"""
        if op.op_type == 'insert':
            self.content = (
                self.content[:op.position] + 
                op.content + 
                self.content[op.position:]
            )
        elif op.op_type == 'delete' and op.position < len(self.content):
            self.content = (
                self.content[:op.position] + 
                self.content[op.position + 1:]
            )
    
    def merge(self, other: 'SimpleText'):
        """
        合并另一个文档的操作
        注意：这是简化实现，真实 CRDT 需要更复杂的冲突解决
        """
        # 找出新的操作
        existing_ops = len(self.operations)
        for op in other.operations:
            if op not in self.operations:
                self.operations.append(op)
        
        # 如果有新操作，重新构建内容
        if len(self.operations) > existing_ops:
            self._rebuild()
    
    def _rebuild(self):
        """根据操作历史重建内容"""
        # 按时间戳排序所有操作
        sorted_ops = sorted(self.operations, key=lambda op: op.timestamp)
        
        # 重新应用所有操作
        self.content = ""
        for op in sorted_ops:
            if op.op_type == 'insert':
                pos = min(op.position, len(self.content))
                self.content = (
                    self.content[:pos] + 
                    op.content + 
                    self.content[pos:]
                )
            elif op.op_type == 'delete':
                pos = min(op.position, len(self.content) - 1)
                if pos >= 0 and pos < len(self.content):
                    self.content = (
                        self.content[:pos] + 
                        self.content[pos + 1:]
                    )
    
    def __str__(self):
        return self.content
    
    def __repr__(self):
        return f"SimpleText(node={self.node_id}, content='{self.content}')"


# 演示简单文本编辑
print("创建两个文档:")
text_a = SimpleText("user-A")
text_b = SimpleText("user-B")

print("\n用户 A 插入 'Hello'")
text_a.insert(0, "Hello")
print(f"  文档 A: '{text_a}'")

time.sleep(0.01)  # 确保时间戳不同

print("\n同步到用户 B")
text_b.merge(text_a)
print(f"  文档 B: '{text_b}'")

time.sleep(0.01)

print("\n用户 B 在末尾插入 ' World'")
text_b.insert(len(str(text_b)), " World")
print(f"  文档 B: '{text_b}'")

time.sleep(0.01)

print("\n用户 A 在开头插入 'Hey '")
text_a.insert(0, "Hey ")
print(f"  文档 A: '{text_a}'")

print("\n双向同步:")
text_a.merge(text_b)
text_b.merge(text_a)
print(f"  文档 A: '{text_a}'")
print(f"  文档 B: '{text_b}'")

print("\n" + "=" * 60 + "\n")


# ============================================================
# 总结
# ============================================================
print("演示完成！\n")
print("CRDT 核心概念:")
print("1. 无需中心协调 - 所有节点可以独立操作")
print("2. 最终一致性 - 同步后所有节点状态相同")
print("3. 交换律 - 操作顺序不影响最终结果")
print("4. 幂等性 - 重复应用相同更新不会改变结果")
print("5. 结合律 - 多次合并的结果与顺序无关")
print("\nCRDT 类型:")
print("• State-based (CvRDT) - 传输完整状态，合并时使用 join 操作")
print("• Operation-based (CmRDT) - 传输操作，需要可靠的消息传递")
print("\n生产级实现:")
print("• Yjs - JavaScript，专注于富文本和实时协作")
print("• Loro - Rust，高性能，支持时间旅行")
print("• Automerge - 通用 CRDT 库，JSON-like 数据结构")

