// import { error } from '@sveltejs/kit';
// export async function load({ fetch, params }) {
//   try {
//     const res = await fetch(`http://localhost:8080/api/group/${params.id}`, {
//       credentials: 'include',
//     });

//     if (!res.ok) {
//       error(res.status, { message: 'Failed to fetch group data' });
//     }

//     const grp = await res.json();
//     if (grp.error) {
//       throw new Error(grp.error || 'Error fetching group');
//     }
//     return { grp };
//   } catch (err) {
//     throw err;
//   }
// }
