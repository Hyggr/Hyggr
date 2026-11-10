// Calls to our Go server. Every route lives under /api.

async function get<T>(path: string): Promise<T> {
	const res = await fetch(`/api${path}`);
	const body = await res.json();
	if (!res.ok) throw new Error(body.error ?? `Request failed (${res.status})`);
	return body as T;
}

export interface InstanceConfig {
	serverName: string;
	publicUrl: string;
}

export interface Root {
	res: string;
}

export const api = {
	config: () => get<InstanceConfig>('/config'),
	root: () => get<Root>('/')
};
