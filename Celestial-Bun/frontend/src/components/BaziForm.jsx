import React from 'react'
import { Calculator, MapPin, Calendar, User, Clock } from 'lucide-react'

const BaziForm = ({ formData, setFormData, onSubmit, isLoading }) => {
  const handleInputChange = (field, value) => {
    setFormData(prev => ({
      ...prev,
      [field]: value
    }))
    
    // 自动计算生肖
    if (field === 'birthTime') {
      const year = new Date(value).getFullYear()
      const zodiac = getZodiac(year)
      setFormData(prev => ({
        ...prev,
        [field]: value,
        zodiac: zodiac
      }))
    }
  }

  const getZodiac = (year) => {
    const zodiacs = ['鼠', '牛', '虎', '兔', '龙', '蛇', '马', '羊', '猴', '鸡', '狗', '猪']
    return zodiacs[(year - 4) % 12]
  }

  const handleSubmit = (e) => {
    e.preventDefault()
    onSubmit(formData)
  }

  const currentZodiac = formData.birthTime ? getZodiac(new Date(formData.birthTime).getFullYear()) : '羊'

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      {/* 基础信息网格 */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="space-y-2">
          <label className="block text-sm font-medium text-zinc-300 flex items-center gap-2">
            <User size={14} />
            姓名
          </label>
          <input
            type="text"
            value={formData.name}
            onChange={(e) => handleInputChange('name', e.target.value)}
            className="w-full px-4 py-3 bg-dark-bg border border-zinc-600 rounded-lg text-white placeholder-zinc-400 focus:border-primary focus:ring-1 focus:ring-primary transition-colors"
            placeholder="请输入姓名"
          />
        </div>

        <div className="space-y-2">
          <label className="block text-sm font-medium text-zinc-300">性别</label>
          <select
            value={formData.gender}
            onChange={(e) => handleInputChange('gender', e.target.value)}
            className="w-full px-4 py-3 bg-dark-bg border border-zinc-600 rounded-lg text-white focus:border-primary focus:ring-1 focus:ring-primary transition-colors"
          >
            <option value="男">男</option>
            <option value="女">女</option>
          </select>
        </div>

        <div className="space-y-2">
          <label className="block text-sm font-medium text-zinc-300 flex items-center gap-2">
            <Calendar size={14} />
            历法
          </label>
          <select
            value={formData.calendar}
            onChange={(e) => handleInputChange('calendar', e.target.value)}
            className="w-full px-4 py-3 bg-dark-bg border border-zinc-600 rounded-lg text-white focus:border-primary focus:ring-1 focus:ring-primary transition-colors"
          >
            <option value="公历">公历</option>
            <option value="农历">农历</option>
          </select>
        </div>

        <div className="space-y-2">
          <label className="block text-sm font-medium text-zinc-300">生肖</label>
          <input
            type="text"
            value={currentZodiac}
            readOnly
            className="w-full px-4 py-3 bg-zinc-800 border border-zinc-600 rounded-lg text-zinc-400"
          />
        </div>
      </div>

      {/* 出生时间 */}
      <div className="space-y-2">
        <label className="block text-sm font-medium text-zinc-300 flex items-center gap-2">
          <Clock size={14} />
          出生时间
        </label>
        <input
          type="datetime-local"
          value={formData.birthTime}
          onChange={(e) => handleInputChange('birthTime', e.target.value)}
          className="w-full px-4 py-3 bg-dark-bg border border-zinc-600 rounded-lg text-white focus:border-primary focus:ring-1 focus:ring-primary transition-colors"
        />
      </div>

      {/* 出生地点 */}
      <div className="space-y-2">
        <label className="block text-sm font-medium text-zinc-300 flex items-center gap-2">
          <MapPin size={14} />
          出生地点
        </label>
        <input
          type="text"
          value={formData.birthLocation}
          onChange={(e) => handleInputChange('birthLocation', e.target.value)}
          className="w-full px-4 py-3 bg-dark-bg border border-zinc-600 rounded-lg text-white placeholder-zinc-400 focus:border-primary focus:ring-1 focus:ring-primary transition-colors"
          placeholder="省 市 区/县"
        />
      </div>

      {/* 创建时间 */}
      <div className="space-y-2">
        <label className="block text-sm font-medium text-zinc-300">创建时间</label>
        <input
          type="text"
          value={new Date().toLocaleString('zh-CN')}
          readOnly
          className="w-full px-4 py-3 bg-zinc-800 border border-zinc-600 rounded-lg text-zinc-400"
        />
      </div>

      {/* 提交按钮 */}
      <button
        type="submit"
        disabled={isLoading}
        className="w-full btn btn-primary py-4 text-lg font-semibold disabled:opacity-50 disabled:cursor-not-allowed"
      >
        {isLoading ? (
          <div className="flex items-center justify-center gap-2">
            <div className="w-5 h-5 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
            计算中...
          </div>
        ) : (
          <div className="flex items-center justify-center gap-2">
            <Calculator size={20} />
            计算八字
          </div>
        )}
      </button>
    </form>
  )
}

export default BaziForm