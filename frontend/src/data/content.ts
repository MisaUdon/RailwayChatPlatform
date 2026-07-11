export interface TimelineItem {
  time: string
  title: string
  detail: string
}

export interface IncidentFact {
  label: string
  value: string
  note?: string
}

export interface VisualizationMetric {
  label: string
  value: number
  note: string
}

export interface TechVisualization {
  title: string
  description: string
  kind: 'twin' | 'phm' | 'warning' | 'emergency'
  stages: string[]
  metrics: VisualizationMetric[]
}

export interface SolutionTech {
  title: string
  courseAnchor: string
  development: string
  principle: string
  role: string
  applications: string[]
  visualization?: TechVisualization
}

export interface CauseSolution {
  slug: string
  title: string
  summary: string
  accidentRole: string
  sourceBasis: string[]
  evidenceFocus: string[]
  solution: string
  tags: string[]
  technologies: SolutionTech[]
}

export const incidentOverview = {
  title: '阿达穆斯高铁事故',
  summary:
    '2026 年 1 月 18 日晚，西班牙 Adamuz 附近发生高速铁路脱轨相撞事故。已公开资料显示，一列 Iryo 高速列车脱轨后侵入邻线，随后与对向 Renfe/Alvia 列车相撞，事故造成 46 人死亡、292 人受伤。',
  disclaimer:
    '本页面用于高铁信息化技术科普。轨道断裂、监测告警、检测维护和应急协同均为基于公开资料整理的复盘主题，不替代最终官方调查结论。',
}

export const incidentFacts: IncidentFact[] = [
  {
    label: '事故链条',
    value: '事故的关键过程包括高速列车脱轨、脱轨车辆侵入相邻线路、对向列车发生碰撞。三个环节连续发生，使事故后果迅速扩大。',
  },
  {
    label: '伤亡后果',
    value: '46 人死亡、292 人受伤。这个结果说明，高速铁路事故一旦涉及邻线侵限，风险会从单列车事故升级为多列车碰撞事故。',
  },
  {
    label: '调查关注',
    value: '公开资料将断轨风险、焊缝或轨道结构状态、轨道电路电压异常、检测维护闭环和邻线应急封锁列为重要线索。',
  },
  {
    label: '技术复盘',
    value: '高铁信息化可从四个方向参与防范同类风险：数字孪生用于结构追溯，PHM 用于状态维护，V&V 用于告警验证，应急智能体用于多源信息协同。',
  },
]

export const incidentTimeline: TimelineItem[] = [
  {
    time: '事故前',
    title: '轨道状态需要连续追踪',
    detail: '高速铁路轨道结构长期承受高频轮轨作用。焊缝、钢轨、扣件和轨道电路状态需要形成连续记录，才能判断风险是否在同一区段累积。',
  },
  {
    time: '事故前一晚',
    title: '轨道电路异常进入调查视野',
    detail: '公开资料提到事故前一晚存在轨道电路电压异常。该线索的关键意义在于提醒监测系统不能只保存数据，还要把异常转化为可确认、可追责的处置流程。',
  },
  {
    time: '事故发生时',
    title: '脱轨与邻线侵限连续发生',
    detail: '脱轨车辆侵入邻线后，对向列车留给调度和司机的反应时间非常有限。此类场景需要自动化封锁、紧急广播和备用通信共同降低二次碰撞概率。',
  },
  {
    time: '事故后',
    title: '多源证据共同还原过程',
    detail: '复盘需要同时整理轨道断口、轨道电路日志、车辆记录、调度命令、救援通信和现场影像。单一证据很难完整解释高速铁路复杂事故。',
  },
]

export const causeSolutions: CauseSolution[] = [
  {
    slug: 'rail-fracture-digital-twin',
    title: '轨道断裂与结构状态风险',
    summary: '轨道断裂是本次事故调查中的核心线索之一。对高速铁路而言，轨道连续性一旦破坏，列车稳定运行条件会迅速恶化。',
    accidentRole:
      '轨道结构风险的危险性在于隐蔽性和累积性。钢轨、焊缝或连接部位的状态变化可能先表现为细微的几何、振动或电气异常；如果这些数据分散在施工、检测和运营系统中，风险就不容易被提前识别。数字孪生的价值，是把每个物理构件和它的施工、检测、维修、监测记录绑定起来，让结构风险具备可追溯的证据链。',
    sourceBasis: [
      '事故发生在西班牙 Adamuz 附近的高速铁路区段。',
      '已公开资料显示，Iryo 列车脱轨后侵入邻线，并与对向 Renfe/Alvia 列车相撞。',
      '断轨、焊缝或轨道结构状态是事故调查中的重要技术线索。',
    ],
    evidenceFocus: ['轨道断口检测', '焊缝与维修记录', '轨道几何状态', '轨道电路日志', '构件位置编码', '历史检测资料'],
    solution:
      '建设线路 BIM 数字孪生，将轨道构件、焊缝、维修记录、检测结果和实时监测数据关联到同一空间对象。系统可按区段聚合风险线索，支持更早发现结构状态异常。',
    tags: ['BIM 数字孪生', '结构追溯', '断轨风险'],
    technologies: [
      {
        title: '线路 BIM 数字孪生',
        courseAnchor: 'BIM 协同设计、工程建设信息化、CPS 与数字孪生',
        development:
          'BIM 在高铁领域最初主要服务设计与施工协同。进入运维阶段后，BIM 可进一步发展为数字孪生底座，承载构件身份、空间位置、维修履历和监测数据。',
        principle:
          '数字孪生以真实线路为对象，为钢轨、焊缝、扣件和轨旁设备建立唯一标识。检测记录、维修工单、轨道电路和车辆运行数据接入同一空间坐标后，系统可以判断风险是否在同一构件或相邻区段持续累积。',
        role:
          '这项技术帮助运维人员从“发现一个异常点”转向“理解一个区段的风险演变”。在事故复盘中，它适合用于还原轨道结构状态和运维记录之间的关系。',
        applications: ['轨道构件全寿命追溯', '焊缝风险定位', '维修记录关联', '运维工单自动定位'],
        visualization: {
          title: '数字孪生证据链',
          description: '该流程展示轨道结构风险如何从物理构件映射到可追溯的运维数据链。',
          kind: 'twin',
          stages: ['构件编码', '施工验收', '检测记录', '实时监测', '风险工单'],
          metrics: [],
        },
      },
    ],
  },
  {
    slug: 'inspection-phm-loop',
    title: '检测维护闭环不足',
    summary: '高速铁路维护不能只依赖单次检查结论，更需要持续的状态评估和异常升级机制。',
    accidentRole:
      '检测维护风险主要体现在数据闭环。轨道缺陷通常存在发展过程，早期信号可能很弱，但如果检测设备、人工复核、维修工单和调度处置之间没有形成闭环，异常就可能停留在记录层面。PHM 的科普意义在于说明：安全维护不是等故障出现，而是根据健康状态变化提前安排检查、限速或维修。',
    sourceBasis: [
      '事故调查关注轨道状态、检测维护记录和相关数据是否及时形成处置。',
      '断轨风险的治理需要同时审查检测数据、维修记录和运营监测结果。',
    ],
    evidenceFocus: ['探伤或巡检记录', '检测人员资质', '检测设备数据', '复核记录', '维修工单闭环', '车辆运行异常'],
    solution:
      '建设线路设施 PHM 平台，汇聚检测、巡检、维修和车辆运行数据，对重点区段生成健康状态评估。高风险对象应触发复核、限速建议或维修工单升级。',
    tags: ['PHM', '状态修', '预测性维护'],
    technologies: [
      {
        title: '轨道设施 PHM',
        courseAnchor: '装备智能检测与运维 PHM、信息感知与处理',
        development:
          'PHM 是预测与健康管理技术，最初广泛用于航空、装备制造等领域。应用到高速铁路后，它可以支持车辆、轨道、接触网、道岔等设施设备的状态维护。',
        principle:
          'PHM 的典型流程包括状态采集、特征提取、健康评估、故障诊断、趋势预测和维修决策。轨道设施场景中，系统会综合检测记录、几何状态、车辆冲击响应和维修历史判断风险。',
        role:
          '这项技术将“是否通过检查”扩展为“健康状态是否在变差”。它适合解释为什么分散的小异常需要被汇总分析，并转化为明确的维修动作。',
        applications: ['焊缝健康评估', '重点区段复核', '维修优先级排序', '检测设备数据治理'],
        visualization: {
          title: 'PHM 状态维护链',
          description: '该流程展示从状态采集到维修决策的预测性维护路径。',
          kind: 'phm',
          stages: ['状态采集', '特征提取', '健康评估', '趋势预测', '维修决策'],
          metrics: [],
        },
      },
    ],
  },
  {
    slug: 'warning-logic-vv',
    title: '监测告警闭环不足',
    summary: '监测系统记录到异常并不等于完成安全预警。关键在于异常是否触发明确、及时、可追踪的处置流程。',
    accidentRole:
      '公开资料围绕事故前一晚的轨道电路电压异常展开了讨论。无论最终调查如何认定直接原因，这一线索都具有科普价值：安全系统不能只依赖单一绝对阈值，也不能把异常长期留在后台记录中。告警规则必须考虑偏离基准、持续时间、变化趋势和人工签收，才能形成真正的安全闭环。',
    sourceBasis: [
      '公开资料提到事故前一晚存在轨道电路电压异常。',
      '围绕该异常是否意味着断轨已经发生，不同调查和运营相关方存在解释差异。',
      '可以确定的是，异常监测、阈值逻辑和告警处置是事故复盘中的重要信息化问题。',
    ],
    evidenceFocus: ['轨道电路电压曲线', '告警阈值配置', '异常持续时间', '值班确认记录', '调度通知记录', '规则验证用例'],
    solution:
      '采用 V&V 方法重构告警规则。规则设计应覆盖绝对阈值、相对偏离、持续时间、变化率和相邻区段一致性；高风险告警应形成弹窗提示、值班签收、调度通知和处置复核。',
    tags: ['V&V', '规则引擎', '安全告警'],
    technologies: [
      {
        title: '安全告警规则引擎与 V&V',
        courseAnchor: '验证与确认技术、高可用架构、列控系统与运行安全监控',
        development:
          '早期监测系统更强调采集和记录。现代铁路安全平台更强调事件驱动和闭环处置，即异常一旦满足规则，就必须进入责任明确的处理流程。',
        principle:
          '规则引擎把电压、电流、区段占用、持续时间和变化率组合成可审计规则。V&V 负责验证这些规则是否符合安全需求，能否在边界场景和故障场景中稳定触发。',
        role:
          '这项技术解释了“有数据”和“有预警”之间的差别。只有经过验证的规则和可追踪的处置流程，才能把监测数据转化为安全能力。',
        applications: ['轨道电路异常告警', '疑似断轨规则验证', '值班签收闭环', '配置变更回归测试'],
        visualization: {
          title: '告警闭环路径',
          description: '该流程展示异常信号如何从后台数据转化为可执行的安全处置。',
          kind: 'warning',
          stages: ['异常采集', '规则判断', '告警触发', '调度确认', '处置复核'],
          metrics: [],
        },
      },
    ],
  },
  {
    slug: 'emergency-adjacent-track',
    title: '邻线封锁与应急协同压力',
    summary: '脱轨车辆侵入邻线后，事故处置进入秒级窗口。人工确认流程很难单独承担全部应急响应压力。',
    accidentRole:
      '本次事故的严重后果与邻线碰撞密切相关。脱轨发生后，关键任务不只是确认本列车状态，还包括判断是否侵入邻线、是否需要立即封锁相邻线路、是否能及时通知对向列车。这个过程对通信、调度和自动化联动提出很高要求。',
    sourceBasis: [
      'Iryo 列车脱轨后侵入邻线，并与对向 Renfe/Alvia 列车发生碰撞。',
      '邻线碰撞使事故从单列车脱轨扩大为多列车相撞事故。',
      '事故处置涉及线路封锁、调度通信、救援协同和现场信息汇聚。',
    ],
    evidenceFocus: ['车载冲击数据', '侵限检测', '邻线占用状态', '紧急广播记录', '备用通信状态', '调度与救援通话时间线'],
    solution:
      '建立“脱轨检测、邻线封锁、多通道广播、应急态势一张图”的联动机制。多模态智能体可用于归档语音、图片、文件和调度记录，辅助救援复盘和科普解释。',
    tags: ['应急联动', '多模态智能体', '态势感知'],
    technologies: [
      {
        title: '脱轨自动封锁与多模态应急智能体',
        courseAnchor: '运行安全监控、AI 应用前景、智能铁路特征',
        development:
          '铁路应急系统正在从人工电话链向事件驱动协同演进。传感器、列控系统、调度系统和智能体协同，可以更快形成统一态势。',
        principle:
          '车载冲击、姿态或制动异常达到阈值后，可触发脱轨或侵限事件。事件同步给列控、调度、邻线列车和应急平台。智能体负责整理通话、图片、文件和调度记录，生成结构化时间线。',
        role:
          '这项技术的科普重点是秒级应急。高速铁路事故中，系统必须尽可能减少人工确认前的风险暴露时间，并让多部门看到同一份态势信息。',
        applications: ['邻线自动封锁', '紧急广播', '备用无线列调', '事故时间线生成', '语音与图片资料问答'],
        visualization: {
          title: '应急联动扩散',
          description: '该流程展示脱轨或侵限事件如何同步到列控、调度和救援系统。',
          kind: 'emergency',
          stages: ['脱轨检测', '邻线封锁', '列车制动', '救援调度', '复盘归档'],
          metrics: [],
        },
      },
    ],
  },
]

export const findCause = (slug: string) => causeSolutions.find((cause) => cause.slug === slug)
