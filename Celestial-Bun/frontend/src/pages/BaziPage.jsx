import React, { useState } from 'react'
import { Edit2, Calculator } from 'lucide-react'
import BaziForm from '../components/BaziForm'
import BaziDisplay from '../components/BaziDisplay'
import DayunDisplay from '../components/DayunDisplay'

const BaziPage = () => {
  const [baziData, setBaziData] = useState(null)
  const [isLoading, setIsLoading] = useState(false)
  const [formData, setFormData] = useState({
    name: '王洋洋',
    gender: '男',
    calendar: '公历',
    birthTime: '2003-06-30T17:00',
    birthLocation: '河南省 南阳市 唐河县'
  })

  const handleFormSubmit = async (data) => {
    setIsLoading(true)
    try {
      const response = await fetch('/api/v1/calculate', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          name: data.name,
          gender: data.gender,
          birth_time: data.birthTime.replace('T', ' ')
        })
      })

      const result = await response.json()
      
      if (result.code === 0) {
        setBaziData(result.data)
      } else {
        alert(result.message || '计算失败')
      }
    } catch (error) {
      console.error('Calculate error:', error)
      alert('网络错误，请重试')
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div className="p-6 lg:p-8 max-w-7xl mx-auto">
      <div className="space-y-6">
        {/* 基本信息卡片 */}
        <div className="card">
          <div className="flex items-center justify-between p-6 border-b border-zinc-700">
            <h3 className="text-lg font-semibold flex items-center gap-2">
              <span className="w-2 h-2 bg-green-500 rounded-full"></span>
              基本信息
            </h3>
            <button className="p-2 hover:bg-zinc-800 rounded-lg transition-colors">
              <Edit2 size={16} className="text-zinc-400" />
            </button>
          </div>
          
          <div className="p-6">
            <BaziForm 
              formData={formData}
              setFormData={setFormData}
              onSubmit={handleFormSubmit}
              isLoading={isLoading}
            />
          </div>
        </div>

        {/* 四柱八字卡片 */}
        {baziData && (
          <div className="card">
            <div className="flex items-center gap-2 p-6 border-b border-zinc-700">
              <span className="w-2 h-2 bg-green-500 rounded-full"></span>
              <h3 className="text-lg font-semibold">四柱八字</h3>
            </div>
            
            <div className="p-6">
              <BaziDisplay baziData={baziData} />
            </div>
          </div>
        )}

        {/* 大运流程卡片 */}
        {baziData && (
          <div className="card">
            <div className="flex items-center gap-2 p-6 border-b border-zinc-700">
              <span className="w-2 h-2 bg-green-500 rounded-full"></span>
              <h3 className="text-lg font-semibold">大运流程</h3>
            </div>
            
            <div className="p-6">
              <DayunDisplay baziData={baziData} />
            </div>
          </div>
        )}
      </div>
    </div>
  )
}

export default BaziPage