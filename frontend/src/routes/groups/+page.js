export async function load({ fetch }) {
  const all = await fetch('http://localhost:8080/api/groups', {
    method: 'GET',
    headers: {
      'content-type': 'application/json',
    },
    credentials: 'include',
  });
  let res = await all.json();

  return { res };
}
