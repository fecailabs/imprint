package techdb

const categoriesJSON = `{
  "1": "CMS",
  "6": "E-commerce",
  "10": "Analytics",
  "11": "Blog",
  "12": "JavaScript framework",
  "18": "Web framework",
  "19": "Miscellaneous",
  "22": "Web server",
  "31": "CDN",
  "32": "Security",
  "33": "WAF",
  "41": "Programming language",
  "59": "JavaScript library",
  "62": "PaaS",
  "88": "Hosting"
}
`

const technologiesJSON = `{
  "Nginx": {
    "cats": [22],
    "headers": { "Server": "nginx(?:/([\\d.]+))?\\;version:\\1" },
    "website": "https://nginx.org",
    "cpe": "cpe:2.3:a:f5:nginx:*:*:*:*:*:*:*:*"
  },
  "Apache": {
    "cats": [22],
    "headers": { "Server": "(?:Apache)(?:/([\\d.]+))?\\;version:\\1" },
    "website": "https://httpd.apache.org"
  },
  "Apache Tomcat": {
    "cats": [22],
    "headers": { "Server": "Apache-Coyote" },
    "implies": ["Java"],
    "website": "https://tomcat.apache.org"
  },
  "Microsoft IIS": {
    "cats": [22],
    "headers": { "Server": "(?:Microsoft-IIS)(?:/([\\d.]+))?\\;version:\\1" },
    "implies": ["Windows Server"],
    "website": "https://www.iis.net"
  },
  "LiteSpeed": {
    "cats": [22],
    "headers": { "Server": "LiteSpeed" },
    "website": "https://www.litespeedtech.com"
  },
  "OpenResty": {
    "cats": [22],
    "headers": { "Server": "openresty(?:/([\\d.]+))?\\;version:\\1" },
    "implies": ["Nginx", "Lua"],
    "website": "https://openresty.org"
  },
  "Caddy": {
    "cats": [22],
    "headers": { "Server": "Caddy" },
    "website": "https://caddyserver.com"
  },
  "Cloudflare": {
    "cats": [31, 33],
    "headers": { "Server": "cloudflare", "CF-RAY": "" },
    "website": "https://www.cloudflare.com"
  },
  "Akamai": {
    "cats": [31],
    "headers": { "Server": "AkamaiGHost", "X-Akamai-Transformed": "" },
    "website": "https://www.akamai.com"
  },
  "Fastly": {
    "cats": [31],
    "headers": { "X-Served-By": "cache-.*-", "X-Fastly-Request-ID": "" },
    "website": "https://www.fastly.com"
  },
  "Varnish": {
    "cats": [31],
    "headers": { "Via": "varnish", "X-Varnish": "" },
    "website": "https://varnish-cache.org"
  },
  "Amazon CloudFront": {
    "cats": [31],
    "headers": { "Via": "CloudFront", "X-Amz-Cf-Id": "" },
    "website": "https://aws.amazon.com/cloudfront"
  },
  "Sucuri": {
    "cats": [33],
    "headers": { "Server": "Sucuri", "X-Sucuri-ID": "" },
    "website": "https://sucuri.net"
  },
  "Imperva": {
    "cats": [33],
    "headers": { "X-Iinfo": "", "Set-Cookie": "visid_incap" },
    "website": "https://www.imperva.com"
  },
  "PHP": {
    "cats": [41],
    "headers": { "X-Powered-By": "PHP(?:/([\\d.]+))?\\;version:\\1" },
    "cookies": { "PHPSESSID": "" },
    "website": "https://www.php.net"
  },
  "ASP.NET": {
    "cats": [18],
    "headers": { "X-AspNet-Version": "([\\d.]+)\\;version:\\1", "X-Powered-By": "ASP\\.NET" },
    "cookies": { "ASP.NET_SessionId": "" },
    "implies": ["Microsoft IIS"],
    "website": "https://dotnet.microsoft.com"
  },
  "Java": {
    "cats": [41],
    "cookies": { "JSESSIONID": "" },
    "website": "https://www.java.com"
  },
  "Node.js": {
    "cats": [41],
    "headers": { "X-Powered-By": "Express" },
    "website": "https://nodejs.org"
  },
  "Express": {
    "cats": [18],
    "headers": { "X-Powered-By": "Express" },
    "implies": ["Node.js"],
    "website": "https://expressjs.com"
  },
  "Ruby on Rails": {
    "cats": [18],
    "headers": { "X-Powered-By": "Phusion Passenger", "Server": "Phusion Passenger" },
    "cookies": { "_rails_session": "" },
    "implies": ["Ruby"],
    "website": "https://rubyonrails.org"
  },
  "Ruby": {
    "cats": [41],
    "headers": { "Server": "(?:Passenger|mod_rails)" },
    "website": "https://www.ruby-lang.org"
  },
  "Lua": {
    "cats": [41],
    "website": "https://www.lua.org"
  },
  "Windows Server": {
    "cats": [19],
    "headers": { "Server": "Microsoft-IIS" },
    "website": "https://www.microsoft.com/windows-server"
  },
  "WordPress": {
    "cats": [1, 11],
    "html": ["<meta name=\"generator\" content=\"WordPress(?: ([\\d.]+))?\\;version:\\1"],
    "scriptSrc": ["/wp-(?:content|includes)/"],
    "headers": { "Link": "/wp-json/" },
    "implies": ["PHP", "MySQL"],
    "website": "https://wordpress.org"
  },
  "Drupal": {
    "cats": [1],
    "html": ["<meta name=\"Generator\" content=\"Drupal(?: ([\\d]+))?\\;version:\\1"],
    "headers": { "X-Generator": "Drupal(?: ([\\d.]+))?\\;version:\\1", "X-Drupal-Cache": "" },
    "implies": ["PHP"],
    "website": "https://www.drupal.org"
  },
  "Joomla": {
    "cats": [1],
    "html": ["<meta name=\"generator\" content=\"Joomla!(?:[ -]([\\d.]+))?\\;version:\\1"],
    "implies": ["PHP"],
    "website": "https://www.joomla.org"
  },
  "Magento": {
    "cats": [6, 1],
    "cookies": { "X-Magento-Vary": "" },
    "scriptSrc": ["/(?:skin|media)/(?:frontend|catalog)/", "mage/"],
    "implies": ["PHP"],
    "website": "https://magento.com"
  },
  "Shopify": {
    "cats": [6],
    "headers": { "X-Shopify-Stage": "", "X-ShopId": "" },
    "html": ["cdn\\.shopify\\.com"],
    "website": "https://www.shopify.com"
  },
  "Ghost": {
    "cats": [1, 11],
    "html": ["<meta name=\"generator\" content=\"Ghost(?: ([\\d.]+))?\\;version:\\1"],
    "website": "https://ghost.org"
  },
  "Laravel": {
    "cats": [18],
    "cookies": { "laravel_session": "" },
    "headers": { "Set-Cookie": "laravel_session" },
    "implies": ["PHP"],
    "website": "https://laravel.com"
  },
  "Django": {
    "cats": [18],
    "cookies": { "csrftoken": "", "django_language": "" },
    "implies": ["Python"],
    "website": "https://www.djangoproject.com"
  },
  "Flask": {
    "cats": [18],
    "headers": { "Server": "Werkzeug(?:/([\\d.]+))?\\;version:\\1" },
    "implies": ["Python"],
    "website": "https://flask.palletsprojects.com"
  },
  "Python": {
    "cats": [41],
    "headers": { "Server": "(?:Werkzeug|gunicorn|Python)" },
    "website": "https://www.python.org"
  },
  "Next.js": {
    "cats": [18, 12],
    "headers": { "X-Powered-By": "Next\\.js", "X-Nextjs-Cache": "" },
    "scriptSrc": ["/_next/static/"],
    "implies": ["React", "Node.js"],
    "website": "https://nextjs.org"
  },
  "Nuxt.js": {
    "cats": [18, 12],
    "html": ["id=\"__nuxt\"", "window\\.__NUXT__"],
    "implies": ["Vue.js", "Node.js"],
    "website": "https://nuxt.com"
  },
  "Spring": {
    "cats": [18],
    "headers": { "X-Application-Context": "" },
    "implies": ["Java"],
    "website": "https://spring.io"
  },
  "React": {
    "cats": [12],
    "html": ["<[^>]+data-reactroot", "id=\"react-root\""],
    "scriptSrc": ["react(?:\\.min)?\\.js", "react-dom"],
    "website": "https://react.dev"
  },
  "Vue.js": {
    "cats": [12],
    "html": ["<[^>]+data-v-[0-9a-f]{8}", "id=\"app\"[^>]*data-server-rendered"],
    "scriptSrc": ["vue(?:\\.min)?\\.js"],
    "website": "https://vuejs.org"
  },
  "Angular": {
    "cats": [12],
    "html": ["<[^>]+ng-version=\"([\\d.]+)\"\\;version:\\1", "<[^>]+ng-app"],
    "scriptSrc": ["angular(?:\\.min)?\\.js"],
    "website": "https://angular.dev"
  },
  "jQuery": {
    "cats": [59],
    "scriptSrc": ["jquery(?:-([\\d.]+))?(?:\\.min)?\\.js\\;version:\\1"],
    "website": "https://jquery.com"
  },
  "Bootstrap": {
    "cats": [59],
    "scriptSrc": ["bootstrap(?:[-.]([\\d.]+))?(?:\\.min)?\\.js\\;version:\\1"],
    "html": ["<link[^>]+bootstrap(?:[-.]([\\d.]+))?(?:\\.min)?\\.css\\;version:\\1"],
    "website": "https://getbootstrap.com"
  },
  "Tailwind CSS": {
    "cats": [59],
    "scriptSrc": ["cdn\\.tailwindcss\\.com"],
    "html": ["tailwindcss"],
    "website": "https://tailwindcss.com"
  },
  "Google Analytics": {
    "cats": [10],
    "scriptSrc": ["google-analytics\\.com/(?:ga|analytics)\\.js", "googletagmanager\\.com/gtag/js"],
    "website": "https://analytics.google.com"
  },
  "Google Tag Manager": {
    "cats": [10],
    "scriptSrc": ["googletagmanager\\.com/gtm\\.js"],
    "html": ["googletagmanager\\.com/ns\\.html"],
    "website": "https://tagmanager.google.com"
  },
  "Hotjar": {
    "cats": [10],
    "scriptSrc": ["static\\.hotjar\\.com"],
    "website": "https://www.hotjar.com"
  },
  "Cloudflare Workers": {
    "cats": [62],
    "headers": { "Server": "cloudflare", "CF-Worker": "" },
    "website": "https://workers.cloudflare.com"
  },
  "Vercel": {
    "cats": [62, 88],
    "headers": { "Server": "Vercel", "X-Vercel-Id": "" },
    "website": "https://vercel.com"
  },
  "Netlify": {
    "cats": [62, 88],
    "headers": { "Server": "Netlify", "X-Nf-Request-Id": "" },
    "website": "https://www.netlify.com"
  },
  "MySQL": {
    "cats": [19],
    "website": "https://www.mysql.com"
  },
  "HSTS": {
    "cats": [32],
    "headers": { "Strict-Transport-Security": "" },
    "website": "https://developer.mozilla.org/docs/Web/HTTP/Headers/Strict-Transport-Security"
  }
}
`
