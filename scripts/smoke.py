#!/usr/bin/env python3
"""Black-box checkout tests. Run after make up. Consumes one stock item."""
import json, os, time, urllib.request, urllib.error, uuid
BASE=os.environ.get('SHOP_URL','http://localhost:7080')
def api(path,method='GET',body=None,token=None,key=None,expect=200):
    headers={'Accept':'application/json'}
    if token: headers['Authorization']='Bearer '+token
    if key: headers['Idempotency-Key']=key
    data=None
    if body is not None: headers['Content-Type']='application/json';data=json.dumps(body).encode()
    request=urllib.request.Request(BASE+path,data=data,headers=headers,method=method)
    try:
        with urllib.request.urlopen(request,timeout=15) as r: code=r.status; raw=r.read()
    except urllib.error.HTTPError as e: code=e.code;raw=e.read()
    assert code==expect,(method,path,code,expect,raw.decode(errors='replace'))
    return json.loads(raw) if raw else None

def wait(path,token,predicate,description):
    until=time.monotonic()+30
    while time.monotonic()<until:
        x=api(path,token=token)
        if predicate(x):return x
        time.sleep(.5)
    raise AssertionError('timeout: '+description+' last='+str(x))

def snapshot(pid): return next(s for s in api('/api/stock') if s['product_id']==pid)
def checkout(pid,qty,token,key):return api('/api/orders','POST',{'items':[{'product_id':pid,'quantity':qty}]},token,key,202)
def main():
    api('/health'); products=api('/api/products'); assert products
    a=api('/api/auth/register','POST',{'email':uuid.uuid4().hex+'@example.com','password':'demo-password'},expect=201); token=a['token']
    b=api('/api/auth/register','POST',{'email':uuid.uuid4().hex+'@example.com','password':'demo-password'},expect=201)
    api('/api/orders',expect=401)
    a2=api('/api/auth/login','POST',{'email':a['email'],'password':'demo-password'});assert a2['user_id']==a['user_id']
    stock=api('/api/stock');chosen=next((s for s in stock if s['available']>=1),None); assert chosen,'no stock left; run make reset then make up'
    pid=chosen['product_id']; before=snapshot(pid); print('PASS auth, catalog, stock')
    # Failure first: no stock consumption
    o=checkout(pid,1,token,uuid.uuid4().hex);path='/api/orders/'+o['id']
    wait(path,token,lambda x:x['payment_ready'],'payment ready')
    reserved=snapshot(pid);assert reserved['on_hand']==before['on_hand'] and reserved['reserved']==before['reserved']+1
    api(path,token=b['token'],expect=404)
    api('/api/payments/'+o['id']+'/simulate','POST',{'outcome':'success'},b['token'],expect=404)
    api('/api/payments/'+o['id']+'/simulate','POST',{'outcome':'failure'},token)
    wait(path,token,lambda x:x['status']=='cancelled','cancelled');assert snapshot(pid)==before
    print('PASS payment failure, release, authorization')
    # Insufficient stock
    qty=before['available']+1;assert qty<=100
    o=checkout(pid,qty,token,uuid.uuid4().hex);wait('/api/orders/'+o['id'],token,lambda x:x['status']=='cancelled','stock rejection');assert snapshot(pid)==before
    print('PASS insufficient stock')
    # Success and replay
    key=uuid.uuid4().hex;o=checkout(pid,1,token,key);same=checkout(pid,1,token,key);assert o['id']==same['id']
    api('/api/orders','POST',{'items':[{'product_id':pid,'quantity':2}]},token,key,409)
    path='/api/orders/'+o['id'];wait(path,token,lambda x:x['payment_ready'],'payment ready')
    pay='/api/payments/'+o['id']+'/simulate';api(pay,'POST',{'outcome':'success'},token);api(pay,'POST',{'outcome':'success'},token)
    wait(path,token,lambda x:x['status']=='confirmed','confirmed');after=snapshot(pid);assert after['on_hand']==before['on_hand']-1 and after['reserved']==before['reserved']
    api(pay,'POST',{'outcome':'failure'},token,expect=409)
    print('PASS successful payment, commit, duplicate requests; all smoke scenarios passed')
if __name__=='__main__':main()
