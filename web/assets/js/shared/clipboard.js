/* shared/clipboard.js - Clipboard helper (FSD: shared layer) */
function copyToClipboard(content) {
  return new Promise(function(resolve) {
    try {
      var textarea = document.createElement('textarea');
      textarea.style.fontSize = '12pt';
      textarea.style.border = '0';
      textarea.style.padding = '0';
      textarea.style.margin = '0';
      textarea.style.position = 'absolute';
      textarea.style.left = '-9999px';
      textarea.style.top = (window.pageYOffset || document.documentElement.scrollTop) + 'px';
      textarea.setAttribute('readonly', '');
      textarea.value = content;
      document.body.appendChild(textarea);
      textarea.select();
      document.execCommand('copy');
      document.body.removeChild(textarea);
      resolve(true);
    } catch (e) {
      resolve(false);
    }
  });
}
