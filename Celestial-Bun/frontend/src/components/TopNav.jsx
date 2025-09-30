import React from 'react'
import { Menu, BarChart3, History, Plus } from 'lucide-react'

const TopNav = ({ title, onMenuClick }) => {
  const getIcon = () => {
    switch (title) {
      case '八字计算':
        return <BarChart3 size={20} />
      case 'AI解读':
        return <div className="text-lg">🤖</div>
      case '历史记录':
        return <History size={20} />
      default:
        return <BarChart3 size={20} />
    }
  }

  return (
    <header className="bg-dark-card border-b border-zinc-700 px-6 py-4 flex items-center justify-between">
      {/* 左侧：菜单按钮和标题 */}
      <div className="flex items-center gap-4">
        <button
          onClick={onMenuClick}
          className="lg:hidden p-2 hover:bg-zinc-800 rounded-lg transition-colors"
        >
          <Menu size={20} />
        </button>
        
        <div className="flex items-center gap-2">
          {getIcon()}
          <h1 className="text-lg font-semibold">{title}</h1>
        </div>
      </div>

      {/* 右侧：操作按钮 */}
      <div className="flex items-center gap-3">
        <button className="btn btn-outline">
          <History size={16} />
          <span className="hidden sm:inline">历史记录</span>
        </button>
        <button className="btn btn-primary">
          <Plus size={16} />
          <span className="hidden sm:inline">新对话</span>
        </button>
      </div>
    </header>
  )
}

export default TopNav