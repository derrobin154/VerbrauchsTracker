// Runs before the first paint so that a dark page never flashes white.
;(function () {
  var choice = null
  try {
    choice = localStorage.getItem('theme')
  } catch (e) {}
  var system = matchMedia('(prefers-color-scheme: dark)')
  window.applyTheme = function (value) {
    choice = value
    var dark = choice === 'dark' || (choice !== 'light' && system.matches)
    document.documentElement.dataset.theme = dark ? 'dark' : 'light'
    document.querySelector('meta[name=theme-color]').content = dark ? '#111315' : '#f6f7f8'
  }
  system.addEventListener('change', function () {
    window.applyTheme(choice)
  })
  window.applyTheme(choice)
})()
