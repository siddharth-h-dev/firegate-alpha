<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount } from 'svelte';

	let openMenu = $state("");
	let cpu = $state("0");
	let mem_total = $state("0")
	let mem_used = $state("0")
	let swap_total = $state("0")
	let swap_used = $state("0")
	let load1 = $state("0.0")

	let prevTime = $state("0")
	let prevNet = $state(null)
	let rx = $state("0")
	let tx = $state("0")
	
	onMount(() => {
		const tick = async () => {
			const API_BASE = `http://${window.location.hostname}:8080`;
			const response = await fetch(`${API_BASE}/api/metrics/dashboard`, {
				method: 'GET',
				credentials: 'include'
			});
			const dd = await response.json();
			console.log(dd);
			cpu = JSON.parse(dd.cpu).toFixed(2);
			const mem = dd.mem;
			mem_total = Math.round( JSON.parse(mem.total) / 1048576 );
			mem_used = Math.round( JSON.parse(mem.used) / 1048576 );
			swap_total = Math.round( JSON.parse(mem.swapTotal) / 1048576 );
			swap_used = Math.round( (JSON.parse(mem.swapTotal) - JSON.parse(mem.swapFree)) / 1048576 );
			const load = dd.load;
			load1 = JSON.parse(load.load1);
			
			const net = dd.net[0];
			const dt = (dd.timestamp - prevTime) / 1000;
			if (prevNet && net) {
				rx = ((net.bytesRecv - prevNet.bytesRecv) / dt / 12500).toFixed(2);
				tx = ((net.bytesSent - prevNet.bytesSent) / dt / 12500).toFixed(2);
			}
			prevTime = dd.timestamp;
			prevNet = dd.net[0];
		};
		
		tick();
		const id = setInterval(tick, 5000);
		return () => clearInterval(id);
	});
	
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
		<div class="dashboard-header">
			<h1>Dashboard</h1>
		</div>
		<div class="dashboard-row">
			<div class="dashboard-card" class:warn={cpu > 70 && cpu <= 90} class:critical={cpu > 90}>
				<p>CPU</p>
				<p>{cpu}%</p>
			</div>
			<div class="dashboard-card" class:warn={(mem_used/mem_total) > 0.8 && (mem_used/mem_total) <= 0.95} class:critical={(mem_used/mem_total) > 0.95}>
				<p>RAM</p>
				<p>{mem_used}MB/{mem_total}MB</p>
			</div>
			<div class="dashboard-card" class:warn={(swap_used/swap_total) > 0.8 && (swap_used/swap_total) <= 0.95} class:critical={(swap_used/swap_total) > 0.95}>
				<p>Swap</p>
				<p>{swap_used}MB/{swap_total}MB</p>
			</div>
			<div class="dashboard-card">
				<p>&darr; {rx}Mb/s</p>
				<p>&uarr; {tx}Mb/s</p>
			</div>
			<div class="dashboard-card">
				<p>Load</p>
				<p>{load1}</p>
			</div>
		</div>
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
		gap: 0px;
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
		width: 48px;
		height: auto;
		object-fit: contain;
	}
	
	h1 {
		margin: 0;
		font-size: 20px;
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
		width: 10rem;
		flex-shrink: 0;
	}
	.content {
		flex-grow: 1;
		padding: 10px;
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
	
	.dashboard-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 5px 10px;
	}
	
	.dashboard-row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 5px 10px;
		gap: 10px;
	}
	
	.dashboard-card {
		background: var(--bg-page3);
		display: flex;
		height: auto;
		border-radius: 8px;
		padding: 1rem;
		flex-grow: 1;
		gap: 30px;
		justify-content: space-between;
		align: center;
	}
	
	.dashboard-card p {
		margin: 0;
		font-size: 16px;
		color: var(--text-main);
	}
	
	.warn { background: #b8863b; }
	.critical { background: #d32f2f; }
</style>
