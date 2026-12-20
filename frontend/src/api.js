// Every business request passes through the API Gateway. Nginx only serves UI/proxies.
export async function api(path, {token, method='GET', body, key, signal}={}) {
  const headers = {Accept:'application/json'};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers['Content-Type']='application/json';
  if (key) headers['Idempotency-Key']=key;
  const response=await fetch(`/api${path}`, {method,headers,body:body===undefined?undefined:JSON.stringify(body),signal});
  const text=await response.text();
  let data; try {data=JSON.parse(text)} catch {data={error:text || 'پاسخ نامعتبر'}}
  if(!response.ok){const e=new Error(data.error || `HTTP ${response.status}`);e.status=response.status;throw e;}
  return data;
}
