import { Link } from 'react-router-dom'
import './houzhang.css'

export function HouzhangRulesPage() {
  return (
    <div className="hz-shell hz-shell--lobby">
      <header className="hz-head">
        <div>
          <p className="hz-eyebrow">规则 1.0</p>
          <h1>后账</h1>
        </div>
        <Link className="hz-link" to="/houzhang">返回大厅</Link>
      </header>
      <article className="hz-rules">
        <p>开局人数和轮数可在大厅自选。走路，遇事，留下后账。行业可以买卖，价格会动。</p>
        <h2>开局</h2>
        <p>随机先手。每人 14 现金、4 人情、3 张手牌。四个行业现价都是 5。人情上限 6、下限 0。</p>
        <h2>回合顺序</h2>
        <ol>
          <li>从牌库抽 1 张手牌，超过 5 张则弃到 5 张。</li>
          <li>最多打出 1 张手牌，也可以不出。</li>
          <li>掷骰走路。疾跑骰点加 2；导航可少走，最少 1 步。</li>
          <li>经过或停留地铁口拿 4 现金，一次移动只拿一次。</li>
          <li>只结算停下的格子。</li>
          <li>同格则由你选一人，双方各从牌库抽 1 张手牌。</li>
          <li>可向一名玩家提出一次交易。</li>
          <li>自己面前的后账剩余回合减 1。挂上的那个回合不减。</li>
        </ol>
        <h2>手牌</h2>
        <p>这锅你的：把自己 1 件尚未到期的坏账交给另一名玩家。对方不能拒绝。由接账玩家从牌库抽 1 张手牌。</p>
        <p>我来接盘：接下别人 1 件尚未到期的后账。接坏账时，你获得 1 人情，并从牌库抽 1 张手牌。接好账不抽牌。</p>
        <p>重新抽卡：你弃 1 张自己的手牌，再从牌库抽 2 张手牌。</p>
        <h2>终局</h2>
        <p>积分 = 现金 + 份额 × 当时现价 + 人情 × 2。最高者胜。并列时现金更多者胜，再并列则人情更多者胜。</p>
      </article>
    </div>
  )
}
