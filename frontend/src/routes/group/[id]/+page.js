import { error } from '@sveltejs/kit';
export async function load({ fetch, params }) {
    try {
        const res = await fetch(`http://localhost:8080/api/group/${params.id}`, {
            credentials: 'include'
        });
        
        if (!res.ok) {
            // Instead of crashing, return an empty object or a clear error
            console.log(res.status); 
            error(res.status, {message : "Failed to fetch group data"});
           //throw new Error("Failed to fetch group data", { cause: res.status });
        }

        const grp = await res.json();
        if (grp.error) {
            
            throw new Error(grp.error || 'Error fetching group');
        }
        return { grp };
    } catch (err) {
        throw err; // Let the error propagate to the +error.svelte page
        // return {
        //     grp: { isMember: false },
        //     error: err instanceof Error ? err.message : 'Unknown error'
        // };
    }
}

