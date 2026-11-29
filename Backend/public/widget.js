window.ConsentWidget = {
  open: function (opts) {
    var popup = document.createElement('div');
    popup.style.position = 'fixed';
    popup.style.top = '0';
    popup.style.left = '0';
    popup.style.width = '100vw';
    popup.style.height = '100vh';
    popup.style.background = 'rgba(0,0,0,0.5)';
    popup.style.display = 'flex';
    popup.style.alignItems = 'center';
    popup.style.justifyContent = 'center';
    popup.style.zIndex = 9999;
    popup.innerHTML = `
      <div style="background:#fff;padding:2em;border-radius:8px;min-width:320px;max-width:90vw;">
        <h3>Consent Request</h3>
        <p>Purpose: <b>${opts.purpose}</b></p>
        <p>Attributes: <b>${opts.attributes.join(', ')}</b></p>
        <button id="consent-approve">Approve</button>
        <button id="consent-deny">Deny</button>
      </div>
    `;
    document.body.appendChild(popup);
    document.getElementById('consent-approve').onclick = function () {
      sendConsent(true);
    };
    document.getElementById('consent-deny').onclick = function () {
      sendConsent(false);
    };
    function sendConsent(approved) {
      fetch('/consents', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          client_id: opts.clientId,
          user_id: opts.userId,
          purpose: opts.purpose,
          attributes: opts.attributes,
          status: approved ? 'granted' : 'revoked'
        })
      })
        .then(r => r.json())
        .then(res => {
          if (opts.callback) opts.callback(res);
          document.body.removeChild(popup);
        });
    }
  }
};
