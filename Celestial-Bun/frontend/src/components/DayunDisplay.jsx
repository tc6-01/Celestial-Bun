import React from 'react'
import { Clock, Calendar, ArrowRight } from 'lucide-react'

const DayunDisplay = ({ baziData }) => {
  // 模拟大运数据
  const dayunInfo = {
    startAge: 9,
    startDays: 2952,
    arrangement: '逆排'
  }

  const dayunPeriods = [
    { age: '9-18岁', year: '2011-2020', current: false },
    { age: '19-28岁', year: '2021-2030', current: true },
    { age: '29-38岁', year: '2031-2040', current: false },
    { age: '39-48岁', year: '2041-2050', current: false }
  ]

  return (
    <div className="space-y-8">
      {/* 基础信息 */}
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div className="bg-dark-bg border border-zinc-600 rounded-xl p-6 text-center">
          <div className="flex items-center justify-center mb-3">
            <Clock className="text-primary" size={20} />
          </div>
          <div className="text-sm text-zinc-400 mb-2">起运年龄</div>
          <div className="text-3xl font-bold text-white">{dayunInfo.startAge}岁</div>
        </div>

        <div className="bg-dark-bg border border-zinc-600 rounded-xl p-6 text-center">
          <div className="flex items-center justify-center mb-3">
            <Calendar className="text-primary" size={20} />
          </div>
          <div className="text-sm text-zinc-400 mb-2">开始天数</div>
          <div className="text-3xl font-bold text-white">{dayunInfo.startDays}天</div>
        </div>

        <div className="bg-dark-bg border border-zinc-600 rounded-xl p-6 text-center">
          <div className="flex items-center justify-center mb-3">
            <ArrowRight className="text-primary" size={20} />
          </div>
          <div className="text-sm text-zinc-400 mb-2">排列方式</div>
          <div className="text-3xl font-bold text-white">{dayunInfo.arrangement}</div>
        </div>
      </div>

      {/* 大运时间线 */}
      <div>
        <h4 className="text-lg font-semibold mb-6 flex items-center gap-2">
          <span className="w-2 h-2 bg-primary rounded-full"></span>
          大运流程
        </h4>
        
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          {dayunPeriods.map((period, index) => (
            <div 
              key={index} 
              className={`
                relative bg-dark-bg border rounded-xl p-6 text-center transition-all duration-200
                ${period.current 
                  ? 'border-primary bg-primary/5 shadow-lg shadow-primary/20' 
                  : 'border-zinc-600 hover:border-zinc-500'
                }
              `}
            >
              {/* 当前运势标识 */}
              {period.current && (
                <div className="absolute -top-2 left-1/2 transform -translate-x-1/2">
                  <span className="bg-primary text-white text-xs px-3 py-1 rounded-full font-medium">
                    当前
                  </span>
                </div>
              )}
              
              <div className="pt-2">
                <div className="text-lg font-semibold mb-2 text-white">
                  {period.age}
                </div>
                <div className="text-sm text-zinc-400">
                  {period.year}
                </div>
              </div>
              
              {/* 连接线 */}
              {index < dayunPeriods.length - 1 && (
                <div className="hidden lg:block absolute top-1/2 -right-2 w-4 h-0.5 bg-zinc-600"></div>
              )}
            </div>
          ))}
        </div>
      </div>

      {/* 五行统计 */}
      {baziData.wuxing_count && (
        <div>
          <h4 className="text-lg font-semibold mb-6 flex items-center gap-2">
            <span className="w-2 h-2 bg-primary rounded-full"></span>
            五行统计
          </h4>
          
          <div className="grid grid-cols-5 gap-3">
            {[
              { name: '木', count: baziData.wuxing_count.wood, color: 'text-green-400' },
              { name: '火', count: baziData.wuxing_count.fire, color: 'text-red-400' },
              { name: '土', count: baziData.wuxing_count.earth, color: 'text-yellow-400' },
              { name: '金', count: baziData.wuxing_count.metal, color: 'text-gray-400' },
              { name: '水', count: baziData.wuxing_count.water, color: 'text-blue-400' }
            ].map((element) => (
              <div key={element.name} className="bg-dark-bg border border-zinc-600 rounded-lg p-4 text-center">
                <div className={`text-2xl font-bold mb-1 ${element.color}`}>
                  {element.count}
                </div>
                <div className="text-sm text-zinc-400">{element.name}</div>
              </div>
            ))}
          </div>
          
          {/* 缺失五行提示 */}
          {baziData.missing_wuxing && baziData.missing_wuxing.length > 0 && (
            <div className="mt-4 p-4 bg-yellow-500/10 border border-yellow-500/20 rounded-lg">
              <div className="text-sm text-yellow-400">
                <strong>缺失五行：</strong>{baziData.missing_wuxing.join('、')}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  )
}

export default DayunDisplay