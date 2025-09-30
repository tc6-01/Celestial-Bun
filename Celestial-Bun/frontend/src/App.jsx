import React, { useState } from 'react'
import Sidebar from './components/Sidebar'
import TopNav from './components/TopNav'
import BaziPage from './pages/BaziPage'
import AIReadingPage from './pages/AIReadingPage'
import HistoryPage from './pages/HistoryPage'
import ProfilePage from './pages/ProfilePage'

function App() {
  const [currentView, setCurrentView] = useState('bazi')
  const [sidebarOpen, setSidebarOpen] = useState(false)

  const renderCurrentPage = () => {
    switch (currentView) {
      case 'bazi':
        return <BaziPage />
      case 'ai-reading':
        return <AIReadingPage />
      case 'history':
        return <HistoryPage />
      case 'profile':
        return <ProfilePage />
      default:
        return <BaziPage />
    }
  }

  const getPageTitle = () => {
    const titles = {
      'bazi': '八字计算',
      'ai-reading': 'AI解读',
      'history': '历史记录',
      'profile': '个人中心'
    }
    return titles[currentView] || '八字计算'
  }

  return (
    <div className="flex h-screen bg-dark-bg text-white overflow-hidden">
      {/* 侧边栏 */}
      <Sidebar 
        currentView={currentView}
        setCurrentView={setCurrentView}
        isOpen={sidebarOpen}
        setIsOpen={setSidebarOpen}
      />
      
      {/* 主内容区域 */}
      <div className="flex-1 flex flex-col overflow-hidden">
        {/* 顶部导航 */}
        <TopNav 
          title={getPageTitle()}
          onMenuClick={() => setSidebarOpen(!sidebarOpen)}
        />
        
        {/* 页面内容 */}
        <main className="flex-1 overflow-y-auto">
          {renderCurrentPage()}
        </main>
      </div>
      
      {/* 移动端遮罩 */}
      {sidebarOpen && (
        <div 
          className="fixed inset-0 bg-black bg-opacity-50 z-40 lg:hidden"
          onClick={() => setSidebarOpen(false)}
        />
      )}
    </div>
  )
}

export default App