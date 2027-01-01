# 装备合成 / 装备速查 界面参考图清单

来源：真实产品网页整页截图（scrapling MCP 无头浏览器抓取，2027-01-01 抓取），已裁切到关键区块并 1600px 宽保存。
目录：`E:\workspace\golden-cc\refs\equip\`

| 文件 | 来源 URL | 设计看点 |
| --- | --- | --- |
| `opgg-tft-items-matrix.jpg` | https://tft.op.gg/game-guide/items | 三层次：顶部「Item table」10×10 散件交叉矩阵（行=列=基础散件，交叉点为成品图标）+ 中间胶囊分类 tab（All/Radiant/Artifacts/Combined/Emblems…）+ 带搜索框的 5 列卡片栅格（图标+名称+数值+描述）。同一页里“矩阵查合成”“列表查细节”分工明确。 |
| `metabot-item-combination-chart.jpg` | https://metabot.gg/en/TFT/items/cheat-sheet | 三角矩阵（只画上三角，避免重复），每格图标自带 S/A/B 稀有度角标和下方小字名称；页面顶部给出“读法说明”（从行/列各取一个散件），属于把“怎么读”写进 UI 的做法。 |
| `tftez-item-combinations.jpg` | https://tftez.gg/items/recipes | 深色金/藏蓝主题：左侧常驻分组侧栏（ITEMS 11 / COMPONENTS 10 / ITEMS 55 / RADIANT 38…带数量）负责导航，右侧主区上方是完整矩阵面板，下方接「CHEAT SHEETS & GUIDES」胶囊链接区——一屏内既有主内容又有通往细项的分流口。 |
| `tftanalytics-component-grid.jpg` | https://tftanalytics.com/en/tools/items | 单页只放一个交互矩阵，但用“Tap a component to highlight its row and column and list its recipes below”把矩阵当控件用，下方 FAQ 折叠问答（含“一共有多少种组合”“铲子能合什么”），把留白补成说明文档。 |
| `tactics-tools-item-cards.jpg` | https://tactics.tools/info/items | 纯卡片流（3 列）：「Craftable」分组标题下每个卡片 = 图标+名称 + 右上角两个散件小图标（合成公式内联在卡片头）+ 数值行 + 效果 + 斜体关键词释义。适合“读效果”场景，公式不占额外空间。 |
| `metatft-items-tier-list.jpg` | https://www.metatft.com/items | 数据表范本：标题下一条筛选条（Ranked / 版本 / 段位 / Type 图标组 + 搜索），表格列含 Tier 徽章、Avg Place、Place Change、Win Rate、Frequency、Popular Units 图标串；行高紧凑、左侧图标列固定。 |
| `dataj-jcc-equip-stats.jpg` | https://www.dataj.cc/equip | 中文金铲铲同类产品：页头一句定位语 + 一行 3 个控件（版本下拉 / 搜索名称 / 装备类型下拉）+ 全宽表格（出场率 / 平均排名 / 前四率 / 登顶率 / 推荐英雄头像串），中文表头与排序箭头，最贴近金铲铲国服语境。 |
| `lockit-dota2-items-filter-table.jpg` | https://lockit.gg/dota2/items | 同类游戏（Dota 2）合成/装备页：搜索框 + 两行多选 facet 胶囊（属性/功能标签，带数量，可叠加“与”逻辑筛选），下面按价格区间分节的数据表。解决“别把装备全堆着”的另一条路——靠 facet 组合把列表收窄。 |

## 抓取失败的候选（未收录，供参考）
- mobalytics.gg/tft/items/combined：Cloudflare 403，截图只是验证页。
- blitz.gg/tft/items 与 /items/overview：前者图标全部 loading 状态、后者 404。
- www.dota2.com/items：被重定向到官网首页。
- zhnmcl.com（弈策助手）、jnchanchanzhizhanwiki.com.cn：仅为落地页 / 占位图陈旧（1.png），无可用装备界面。
