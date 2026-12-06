package main

// docsStyle adjusts the documentation chrome and supports the theme
// switcher. It is emitted after Bulma's stylesheet, so it wins the cascade.
const docsStyle = `<style>
.box {
	box-shadow: 0 0.25em 0.5em -0.25em hsla(var(--bulma-shadow-h), var(--bulma-shadow-s), var(--bulma-shadow-l), 0.08),
		0 0 0 1px var(--bulma-border-weak);
}
pre.box {
	background-color: var(--bulma-scheme-main-bis);
	box-shadow: 0 0 0 1px var(--bulma-border-weak);
}
.checkbox input,
.radio input {
	margin-inline-end: 0.5em;
}
html[data-theme=light] {
	color-scheme: light;
}
html[data-theme=dark] {
	color-scheme: dark;
}
#theme-switcher .bx {
	display: none;
}
html:not([data-theme]) #theme-switcher .bx-desktop,
html[data-theme=light] #theme-switcher .bx-sun,
html[data-theme=dark] #theme-switcher .bx-moon {
	display: inline-block;
}
</style>`

// themeScript applies the persisted theme before first paint and cycles
// system → light → dark when the navbar button is activated.
const themeScript = `<script>
(function () {
	var KEY = 'templaui-theme';
	var modes = ['system', 'light', 'dark'];
	var labels = { system: 'System', light: 'Light', dark: 'Dark' };

	function stored() {
		try {
			var mode = localStorage.getItem(KEY);
			return modes.indexOf(mode) >= 0 ? mode : 'system';
		} catch (e) {
			return 'system';
		}
	}

	function apply(mode) {
		if (mode === 'system') {
			document.documentElement.removeAttribute('data-theme');
		} else {
			document.documentElement.setAttribute('data-theme', mode);
		}
	}

	apply(stored());

	document.addEventListener('DOMContentLoaded', function () {
		var button = document.getElementById('theme-switcher');
		if (!button) {
			return;
		}
		var label = document.getElementById('theme-switcher-label');

		function render() {
			var mode = stored();
			button.setAttribute('data-mode', mode);
			button.setAttribute('aria-label', 'Color theme: ' + labels[mode] + '. Activate to change.');
			if (label) {
				label.textContent = labels[mode];
			}
		}

		button.addEventListener('click', function () {
			var mode = stored();
			var next = modes[(modes.indexOf(mode) + 1) % modes.length];
			try {
				localStorage.setItem(KEY, next);
			} catch (e) {
				// Storage can be unavailable; the theme still changes for
				// this page view.
			}
			apply(next);
			render();
		});

		render();
	});
})();
</script>`
