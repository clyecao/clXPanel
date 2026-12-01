import type { Locale } from './i18n';

// UI strings for the marketing chrome (landing page hero/features/footer + the
// shared navbar labels). The docs *pages* are translated as MDX under
// content/docs/{locale}; this covers the React-rendered home page and nav that
// can't live in MDX. English is the source; fa/ru/zh fall back to en.
//
// Convention matches the docs: translate prose only — product/protocol names
// (3x-ui, Xray, VLESS, REALITY, x25519, Docker, REST API, …) stay in Latin.
export interface SiteMessages {
  tagline: string;
  getStarted: string;
  viewOnGitHub: string;
  documentation: string;
  docs: string;
  stars: string;
  forks: string;
  latest: string;
  copyCommand: string;
  copied: string;
  featuresHeading: string;
  featuresSubtitle: string;
  // Order matches the icon list in components/home/features.tsx.
  features: { title: string; description: string }[];
  // Footer license line: `{app} — {before}<a>GPL-3.0</a>{after}` (spacing baked in).
  licenseBefore: string;
  licenseAfter: string;
}

const en: SiteMessages = {
  tagline: 'Manage proxy servers, clients, and subscriptions from a web browser',
  getStarted: 'Get started',
  viewOnGitHub: 'View on GitHub',
  documentation: 'Documentation',
  docs: 'Docs',
  stars: 'stars',
  forks: 'forks',
  latest: 'latest',
  copyCommand: 'Copy install command',
  copied: 'Copied',
  featuresHeading: 'Features for server operators',
  featuresSubtitle:
    'Manage routing, monitor traffic, and publish client subscriptions from one dashboard.',
  features: [
    {
      title: 'Every major protocol',
      description:
        'VLESS, VMess, Trojan, Shadowsocks, WireGuard, Hysteria2, SOCKS, HTTP and Dokodemo-door — managed from one panel.',
    },
    {
      title: 'REALITY & XTLS-Vision',
      description:
        'First-class support for VLESS + REALITY with x25519 keys, short IDs and the xtls-rprx-vision flow for stealth and speed.',
    },
    {
      title: 'Clients & traffic control',
      description:
        'Per-client traffic quotas, expiry dates, IP limits and live online status, with one-click share links and QR codes.',
    },
    {
      title: 'Multi-node & subscriptions',
      description:
        'Coordinate multiple servers, managed hosts and external proxies, and serve VLESS / Clash / JSON subscriptions.',
    },
    {
      title: 'Telegram & Discord bots',
      description:
        'Built-in Telegram and Discord notifications for traffic caps, expiry warnings and system load, plus admin actions.',
    },
    {
      title: 'Self-hosted & scriptable',
      description:
        'A single Go binary or Docker image, an SQLite/PostgreSQL backend, and a full REST API for automation.',
    },
  ],
  licenseBefore: 'released under the ',
  licenseAfter: ' license.',
};

const fa: SiteMessages = {
  tagline: 'مدیریت سرورهای پروکسی، کلاینت‌ها و اشتراک‌ها از طریق مرورگر',
  getStarted: 'شروع کنید',
  viewOnGitHub: 'مشاهده در GitHub',
  documentation: 'مستندات',
  docs: 'مستندات',
  stars: 'ستاره',
  forks: 'فورک',
  latest: 'آخرین',
  copyCommand: 'کپی دستور نصب',
  copied: 'کپی شد',
  featuresHeading: 'امکانات مدیریت سرور',
  featuresSubtitle: 'مسیریابی، پایش ترافیک و انتشار اشتراک‌های کلاینت را از یک داشبورد مدیریت کنید.',
  features: [
    {
      title: 'همه‌ی پروتکل‌های اصلی',
      description:
        'VLESS، VMess، Trojan، Shadowsocks، WireGuard، Hysteria2، SOCKS، HTTP و Dokodemo-door — همه از یک پنل مدیریت می‌شوند.',
    },
    {
      title: 'REALITY و XTLS-Vision',
      description:
        'پشتیبانی درجه‌یک از VLESS + REALITY با کلیدهای x25519، short ID‌ها و فلوی xtls-rprx-vision برای مخفی‌کاری و سرعت.',
    },
    {
      title: 'کلاینت‌ها و کنترل ترافیک',
      description:
        'سهمیه‌ی ترافیک برای هر کلاینت، تاریخ انقضا، محدودیت IP و وضعیت آنلاینِ زنده، همراه با لینک‌های اشتراک‌گذاری و کدهای QR تنها با یک کلیک.',
    },
    {
      title: 'چندنودی و سابسکریپشن‌ها',
      description:
        'هماهنگ‌سازی چند سرور، هاست‌های مدیریت‌شده و پروکسی‌های خارجی، و ارائه‌ی سابسکریپشن‌های VLESS / Clash / JSON.',
    },
    {
      title: 'ربات‌های Telegram و Discord',
      description:
        'اعلان‌های داخلیِ Telegram و Discord برای سقف ترافیک، هشدار انقضا و بار سیستم، به‌علاوه‌ی کنش‌های مدیریتی.',
    },
    {
      title: 'خودمیزبان و قابل‌اسکریپت',
      description:
        'یک باینری Go یا ایمیج Docker، بک‌اندِ SQLite/PostgreSQL، و یک REST API کامل برای خودکارسازی.',
    },
  ],
  licenseBefore: 'تحت مجوز ',
  licenseAfter: ' منتشر شده است.',
};

const ru: SiteMessages = {
  tagline: 'Управляйте прокси-серверами, клиентами и подписками из браузера',
  getStarted: 'Начать',
  viewOnGitHub: 'Открыть на GitHub',
  documentation: 'Документация',
  docs: 'Документация',
  stars: 'звёзд',
  forks: 'форков',
  latest: 'последняя',
  copyCommand: 'Скопировать команду установки',
  copied: 'Скопировано',
  featuresHeading: 'Возможности для администратора',
  featuresSubtitle:
    'Настраивайте маршрутизацию, отслеживайте трафик и публикуйте подписки в одной панели.',
  features: [
    {
      title: 'Все основные протоколы',
      description:
        'VLESS, VMess, Trojan, Shadowsocks, WireGuard, Hysteria2, SOCKS, HTTP и Dokodemo-door — под управлением из одной панели.',
    },
    {
      title: 'REALITY и XTLS-Vision',
      description:
        'Первоклассная поддержка VLESS + REALITY с ключами x25519, short ID и потоком xtls-rprx-vision для скрытности и скорости.',
    },
    {
      title: 'Клиенты и контроль трафика',
      description:
        'Квоты трафика по клиентам, даты окончания, лимиты IP и статус «онлайн» в реальном времени, плюс ссылки-подписки и QR-коды в один клик.',
    },
    {
      title: 'Мультинода и подписки',
      description:
        'Координация нескольких серверов, управляемых хостов и внешних прокси, а также выдача подписок VLESS / Clash / JSON.',
    },
    {
      title: 'Telegram- и Discord-боты',
      description:
        'Встроенные уведомления Telegram и Discord о лимитах трафика, истечении срока и нагрузке системы, а также действия администратора.',
    },
    {
      title: 'Свой хостинг и скрипты',
      description:
        'Один бинарный файл Go или Docker-образ, бэкенд SQLite/PostgreSQL и полноценный REST API для автоматизации.',
    },
  ],
  licenseBefore: 'распространяется под лицензией ',
  licenseAfter: '.',
};

const zh: SiteMessages = {
  tagline: '在浏览器中管理代理服务器、客户端和订阅',
  getStarted: '开始使用',
  viewOnGitHub: '在 GitHub 上查看',
  documentation: '文档',
  docs: '文档',
  stars: '星标',
  forks: '复刻',
  latest: '最新',
  copyCommand: '复制安装命令',
  copied: '已复制',
  featuresHeading: '服务器管理功能',
  featuresSubtitle: '在同一个面板中配置路由、查看流量并发布客户端订阅。',
  features: [
    {
      title: '支持所有主流协议',
      description:
        'VLESS、VMess、Trojan、Shadowsocks、WireGuard、Hysteria2、SOCKS、HTTP 和 Dokodemo-door —— 全部在一个面板中管理。',
    },
    {
      title: 'REALITY 与 XTLS-Vision',
      description:
        '一流支持 VLESS + REALITY，配备 x25519 密钥、short ID 和 xtls-rprx-vision 流，兼顾隐蔽与速度。',
    },
    {
      title: '客户端与流量控制',
      description:
        '为每个客户端设置流量配额、到期日期、IP 限制和实时在线状态，并支持一键分享链接和二维码。',
    },
    {
      title: '多节点与订阅',
      description: '协调多台服务器、托管主机和外部代理，并提供 VLESS / Clash / JSON 订阅。',
    },
    {
      title: 'Telegram 与 Discord 机器人',
      description:
        '内置 Telegram 和 Discord 通知，覆盖流量上限、到期提醒和系统负载，并支持管理员操作。',
    },
    {
      title: '自托管且可脚本化',
      description:
        '单个 Go 二进制文件或 Docker 镜像、SQLite/PostgreSQL 后端，以及用于自动化的完整 REST API。',
    },
  ],
  licenseBefore: '基于 ',
  licenseAfter: ' 许可证发布。',
};

const messages: Record<Locale, SiteMessages> = { en, fa, ru, zh };

export function getSiteMessages(lang: string): SiteMessages {
  return messages[lang as Locale] ?? en;
}
