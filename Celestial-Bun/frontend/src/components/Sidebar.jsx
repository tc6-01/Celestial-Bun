import React from 'react'
import { 
  BarChart3, 
  Circle, 
  Bot, 
  History, 
  User, 
  FileText,
  Sparkles 
} from 'lucide-react'

const Sidebar = ({ currentView, setCurrentView, isOpen, setIsOpen }) => {
  const mainFeatures = [
    { id: 'bazi', name: '八字计算', icon: BarChart3 },
    { id: 'plum', name: '梅花易数', icon: Circle },
    { id: 'ai-reading', name: 'AI解读', icon: Bot },
    { id: 'history', name: '历史记录', icon: History }
  ]

  const personalFeatures = [
    { id: 'profile', name: '个人中心', icon: User },
    { id: 'plan', name: '订阅计划', icon: FileText }
  ]

  const handleNavClick = (viewId) => {
    setCurrentView(viewId)
    setIsOpen(false) // 移动端点击后关闭侧边栏
  }

  return (
    <>
      <aside className={`
        fixed lg:static inset-y-0 left-0 z-50
        w-80 bg-dark-sidebar border-r border-zinc-700
        transform transition-transform duration-300 ease-in-out
        flex flex-col
        ${isOpen ? 'translate-x-0' : '-translate-x-full lg:translate-x-0'}
      `}>
        {/* Logo区域 */}
        <div className="p-6 border-b border-zinc-700">
          <div className="flex items-center gap-3">
            <div className="text-2xl text-primary">
              <Sparkles />
            </div>
            <div>
              <h2 className="text-lg font-semibold">玄学工坊</h2>
              <p className="text-sm text-zinc-400">AI命理解读</p>
            </div>
          </div>
        </div>

        {/* 导航菜单 */}
        <nav className="flex-1 py-6 overflow-y-auto">
          {/* 主要功能 */}
          <div className="mb-8">
            <h3 className="px-6 mb-3 text-xs font-medium text-zinc-500 uppercase tracking-wider">
              主要功能
            </h3>
            <ul>
              {mainFeatures.map((item) => {
                const Icon = item.icon
                return (
                  <li key={item.id}>
                    <button
                      onClick={() => handleNavClick(item.id)}
                      className={`nav-item w-full text-left ${
                        currentView === item.id ? 'active' : ''
                      }`}
                    >
                      <Icon size={18} />
                      <span>{item.name}</span>
                    </button>
                  </li>
                )
              })}
            </ul>
          </div>

          {/* 个人中心 */}
          <div>
            <h3 className="px-6 mb-3 text-xs font-medium text-zinc-500 uppercase tracking-wider">
              个人中心
            </h3>
            <ul>
              {personalFeatures.map((item) => {
                const Icon = item.icon
                return (
                  <li key={item.id}>
                    <button
                      onClick={() => handleNavClick(item.id)}
                      className={`nav-item w-full text-left ${
                        currentView === item.id ? 'active' : ''
                      }`}
                    >
                      <Icon size={18} />
                      <span>{item.name}</span>
                    </button>
                  </li>
                )
              })}
            </ul>
          </div>
        </nav>

        {/* 用户信息 */}
        <div className="p-6 border-t border-zinc-700">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 bg-primary rounded-full flex items-center justify-center font-semibold">
              R
            </div>
            <div className="flex-1">
              <div className="font-medium">roubao</div>
              <div className="text-sm text-zinc-400">普通用户</div>
            </div>
          </div>
        </div>
      </aside>
    </>
  )
}

export default Sidebar