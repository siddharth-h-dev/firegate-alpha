<script lang="ts">
	import { goto } from '$app/navigation';
	let openMenu = $state("");
	
	function toggleMenu(menuName) {
		openMenu = openMenu == menuName ? "" : menuName;
	}
	
	async function checkNredirect() {
		try {
			const API_BASE = `http://${window.location.hostname}:8080`;
			const response = await fetch(`${API_BASE}/api/auth/session`, {
				method: 'GET',
				credentials: 'include'
			});
			
			if (!response.ok) {
				alert(`Backend Error: ${response.status} - Redirecting to Login page...`);
				throw new Error(`Backend Error: ${response.status}`);
				goto('/');
				return;
			}
			
			const data = await response.json();
			if (!data.authenticated) {
				goto('/');
				return;
			}
		}  catch (err: any) {
			if(err instanceof TypeError && err.message.includes('fetch')) {
				alert('CRITICAL: Could not connect to the Firegate Backend. Redirecting to Login page...');
				goto('/');
				return;
			}
			alert(`An error (${err}) has occured during authentication. Redirectiong to Login page...`)
			goto('/');
		}
	}
	
	$effect(() => {
		checkNredirect();
	})
</script>

<header class="header">
	<div class="header-left">
		<img src="/assets/logo.png" alt="Firegate Alpha Logo" class="logo" />
		<h1>Firegate Alpha</h1>
	</div>
	<div class="header-right">
		<button onclick={handleLogout} class="logout-btn">Logout</button>
	</div>
</header>

<main class="page">
	<aside class="sidebar">
		<nav class="sidebar-menu">
			<div class="tree-node" class:is-open={openMenu == 'lobby'}>
				<button class="tree-toggle" aria-expanded="false" onclick={() => toggleMenu('lobby')}>Lobby</button>
				<div class="tree-submenu">
					<div class="submenu-inner">
						<a href="/ui/core/dashboard" class="submenu-item">Dashboard</a>
						<a href="/ui/core/license" class="submenu-item">License</a>
					</div>
				</div>
			</div>
			<div class="tree-node" class:is-open={openMenu == 'system'}>
				<button class="tree-toggle" aria-expanded="false" onclick={() => toggleMenu('system')}>System</button>
				<div class="tree-submenu">
					<div class="submenu-inner">
						<a href="/ui/system/access" class="submenu-item">Access</a>
						<a href="/ui/system/firmware" class="submenu-item">Firmware</a>
						<a href="/ui/system/interfaces" class="submenu-item">Interfaces</a>
						<a href="/ui/system/settings" class="submenu-item">Settings</a>
					</div>
				</div>
			</div>
			<div class="tree-node" class:is-open={openMenu == 'gitops'}>
				<button class="tree-toggle" aria-expanded="false" onclick={() => toggleMenu('gitops')}>GitOps</button>
				<div class="tree-submenu">
					<div class="submenu-inner">
						<a href="/ui/git/repos/nftables" class="submenu-item">Nftables Repo</a>
						<a href="/ui/git/repos/suricata" class="submenu-item">Suricata Repo</a>
						<a href="/ui/git/repos/system" class="submenu-item">System Repo</a>
						<a href="/ui/git/repos/tor" class="submenu-item">Tor Repo</a>
						<a href="/ui/git/repos/unbound" class="submenu-item">Unbound Repo</a>
					</div>
				</div>
			</div>
			<div class="tree-node" class:is-open={openMenu == 'services'}>
				<button class="tree-toggle" aria-expanded="false" onclick={() => toggleMenu('services')}>Services</button>
				<div class="tree-submenu">
					<div class="submenu-inner">
						<a href="/ui/services/nftables" class="submenu-item">Nftables Firewall</a>
						<a href="/ui/services/suricata" class="submenu-item">Suricata IDS/IPS</a>
						<a href="/ui/services/unbound" class="submenu-item">Unbound DNS</a>
						<a href="/ui/services/tor" class="submenu-item">Tor</a>
					</div>
				</div>
			</div>
			<div class="tree-node" class:is-open={openMenu == 'power'}>
				<button class="tree-toggle" aria-expanded="false" onclick={() => toggleMenu('power')}>Power</button>
				<div class="tree-submenu">
					<div class="submenu-inner">
						<a href="/ui/system/reboot" class="submenu-item">Reboot</a>
						<a href="/ui/system/poweroff" class="submenu-item">Power off</a>
					</div>
				</div>
			</div>
		</nav>
	</aside>
	<section class="content">
		<h1>License</h1>
		<li>
			<p>Firegate Alpha is Copyright (C) 2026 Siddharth H.</p>
			<p>Firegate Alpha (including its custom scripts, configurations and build systems) is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.</p>
			<p>This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.</p>
			<p>You should have received a copy of the GNU General Public License along with this program. If not, see <a href="https://www.gnu.org/licenses/">https://www.gnu.org/licenses/</a>.</p>
			<p>Firegate Alpha is based on Alpine Linux.</p>
			<p>Firegate Alpha includes various freely available software packages and ports such as Suricata, Unbound, Nftables, etc.</p>
		</li>
	</section>
</main>
<style>
	:global(html), :global(body) {
		--bg-page: #000000;
		--bg-page2: #0a0a0a;
		--bg-page3: #121212;
		--border-color: #262626;
		--text-main: #ffffff;
		--text-muted: #a3a3a3;
		--accent: #ff6600;
		--accent-hover: #cc5200;
		--sidebar-text: #ffffff;
	}				
	
	.page {
		min-height: calc(100vh - 72px);
		min-width: 100vw;
		display: flex;
		gap: 30px;
		overflow: hidden;
		background: var(--bg-page);
	}

	.header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		background: var(--bg-page2);
		padding: 15px 30px;
	}
	
	.header-left {
		display: flex;
		align-items: center;
		gap: 15px;
	}
	
	.logo {
		width: 64px;
		height: auto;
		object-fit: contain;
	}
	
	h1 {
		margin: 0;
		font-size: 24px;
		color: var(--text-main);
	}
	
	p {
		color: var(--text-main);
	}
	
	.header-right {
		display: flex;
		align-items: center;
	}
	
	.logout-btn {
		background: var(--accent);
		color: #000000;
		font-weight: 700;
		font-size: 0.875rem;
		padding: 0.625rem 1rem;
		border: none;
		border-radius: 2px;
		cursor: pointer;
	}
	
	.logout-btn:hover {
		background: var(--accent-hover);
	}
	
	.sidebar {
		background: var(--bg-page2);
		width: 15rem;
		flex-shrink: 0;
	}
	.content {
		flex-grow: 1;
		padding: 2rem;
		overflow-y: auto;
	}

	.sidebar-menu {
		padding: 0;	
	}

	
	.tree-toggle {
		display: flex;
		justify-content: space-between;
		align-items: center;
		width: 100%;
		padding: 0.25rem 0.25rem;
		background: none;
		border: none;
		color: var(--sidebar-text);
		text-decoration: none;
		text-align: left;
		font-size: 1rem;
		cursor: pointer;
		box-sizing: border-box;
	}
	.tree-toggle:hover {
		background: var(--bg-page3);
	}
	
	.tree-submenu {
		display: grid;
		grid-template-rows: 0fr;
		transition: grid-template-rows 0.2s ease-out;
		overflow: hidden;
	}
	
	.tree-node.is-open .tree-submenu {
		grid-template-rows: 1fr;
	}
	
	.submenu-item {
		min-height: 0;
		display: block;
		padding: 0.25rem 1.5rem 0.25rem 2.5rem;
		color: var(--sidebar-text);
		text-decoration: none;
		transition: padding 0.2s ease-out;
	}
	
	.submenu-inner {
		overflow: hidden;
	}
	
	.submenu-item:hover {
		background-color: var(--bg-page3);
	}
</style>
