import React from 'react'

const BaziDisplay = ({ baziData }) => {
  const pillars = [
    { type: '年柱', data: baziData.bazi.year, color: 'text-blue-400' },
    { type: '月柱', data: baziData.bazi.month, color: 'text-yellow-400' },
    { type: '日柱', data: baziData.bazi.day, color: 'text-green-400' },
    { type: '时柱', data: baziData.bazi.hour, color: 'text-purple-400' }
  ]

  const getNayin = (tiangan, dizhi) => {
    // 简化的纳音对照表
    const nayinMap = {
      '甲子': '海中金', '乙丑': '海中金',
      '丙寅': '炉中火', '丁卯': '炉中火',
      '戊辰': '大林木', '己巳': '大林木',
      '庚午': '路旁土', '辛未': '路旁土',
      '壬申': '剑锋金', '癸酉': '剑锋金',
      '甲戌': '山头火', '乙亥': '山头火'
    }
    
    const key = tiangan + dizhi
    return nayinMap[key] || '山头火'
  }

  const getShensha = (type) => {
    // 简化的十神对照
    const shenshaMap = {
      '年柱': '正印',
      '月柱': '偏财', 
      '日柱': '比肩',
      '时柱': '偏印'
    }
    return shenshaMap[type] || '比肩'
  }

  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      {pillars.map((pillar, index) => (
        <div key={index} className="bg-dark-bg border border-zinc-600 rounded-xl p-6 text-center relative overflow-hidden">
          {/* 背景装饰 */}
          <div className="absolute inset-0 bg-gradient-to-br from-transparent to-zinc-800/20"></div>
          
          <div className="relative z-10">
            {/* 柱类型 */}
            <div className="text-sm text-zinc-400 mb-3 font-medium">
              {pillar.type}
            </div>
            
            {/* 天干 */}
            <div className={`text-4xl font-bold mb-1 ${pillar.color}`}>
              {pillar.data.tiangan}
            </div>
            
            {/* 地支 */}
            <div className="text-4xl font-bold mb-4 text-yellow-400">
              {pillar.data.dizhi}
            </div>
            
            {/* 五行 */}
            <div className="bg-zinc-700/50 rounded-full px-3 py-1 text-xs font-medium mb-3 inline-block">
              {pillar.data.wuxing}
            </div>
            
            {/* 十神 */}
            <div className="text-sm text-zinc-300 mb-2">
              {getShensha(pillar.type)}
            </div>
            
            {/* 纳音 */}
            <div className="text-xs text-zinc-500">
              纳音：{getNayin(pillar.data.tiangan, pillar.data.dizhi)}
            </div>
          </div>
        </div>
      ))}
    </div>
  )
}

export default BaziDisplay