"""Runs public server programs in containers without a network, lets something go wrong, and keeps what they print."""
import os
import random
import subprocess
import sys
import threading
import time

HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.environ.get('OUT', HERE + '/../raw')
CORES = os.environ.get('CPUS', '0,1,6,7,8,9,14,15')
NODE = 'node@sha256:94e2ee3f505eff24c7ce2b866a6df9285f9652c42c9beefd1070ec3effc13e1f'
IMAGE = dict(line.split() for line in open(HERE + '/images.txt'))
JOBS = {}


def job(f):
    JOBS[f.__name__] = f
    return f


class Server:
    def __init__(self, name, *command, options=(), entry=None, user=None):
        self.user = user
        self.name, self.box, self.chance = name, 'logs-' + name, random.Random(name)
        args = ['docker', 'run', '--rm', '-d', '--pull', 'never', '--name', self.box, '--hostname', 'app-1', '--add-host', 'app-1:127.0.0.1', '--network', 'none',
                '--cpuset-cpus', CORES, '--memory', '3g', '-v', f'{HERE}/given:/given:ro', *options]
        if entry:
            args += ['--entrypoint', entry]
        subprocess.run([*args, IMAGE[name], *command], check=True, stdout=subprocess.DEVNULL)
        self.file = open(f'{OUT}/{name}.log', 'wb')
        self.reader = subprocess.Popen(['docker', 'logs', '-f', self.box], stdout=self.file, stderr=subprocess.STDOUT)

    def run(self, line, more=None):
        got = subprocess.run(['docker', 'exec', '-i', *(['-u', self.user] if self.user else []), self.box, 'sh', '-c', line], input=more, capture_output=True, text=True, timeout=300)
        if os.environ.get('LOUD'):
            print(self.name, got.returncode, (got.stdout + got.stderr)[-400:])
        return got.stdout

    def beside(self, image, *command, options=()):
        got = subprocess.run(['docker', 'run', '--rm', '--pull', 'never', '--network', f'container:{self.box}', '--cpuset-cpus', CORES,
                              *options, image, *command], capture_output=True, text=True, timeout=400)
        if os.environ.get('LOUD') or got.returncode:
            print(self.name, 'beside', got.returncode, (got.stdout + got.stderr)[-500:])
        return got.stdout

    def client(self, name=None):
        return self.beside(NODE, 'node', f'/make/clients/{name or self.name}.mjs',
                           options=['-v', f'{HERE}:/make:ro', '-e', f'SEED={self.chance.randrange(1, 10**6)}'])

    def wait(self, a, b=None):
        time.sleep(a if b is None else self.chance.uniform(a, b))

    def stop(self, grace=20):
        subprocess.run(['docker', 'stop', '-t', str(grace), self.box], capture_output=True)
        self.reader.wait(60)
        self.file.close()


def clean(name):
    file = f'{OUT}/{name}.log'
    text = open(file, 'rb').read()
    open(file, 'wb').write(text.replace(os.uname().release.encode(), b'6.12.0'))


def sh(name, line, options=()):
    return Server(name, '-c', line, entry='/bin/sh', options=options)


def together(*works):
    threads = [threading.Thread(target=w) for w in works]
    for t in threads:
        t.start()
        time.sleep(.2)
    return threads


@job
def postgres():
    keys = ['log_line_prefix=%m [%p] %q%u@%d ', 'log_connections=on', 'log_disconnections=on', 'log_min_duration_statement=250', 'deadlock_timeout=700ms',
            'log_lock_waits=on', 'max_connections=9']
    s = Server('postgres', 'postgres', *[x for k in keys for x in ('-c', k)], options=['-e', 'POSTGRES_HOST_AUTH_METHOD=trust', '-e', 'POSTGRES_DB=shop'])
    s.wait(12)
    c = s.chance

    def q(text, who='shop_api'):
        return s.run(f'psql -U {who} -d shop', text)
    q('create role shop_api login superuser; create role report login; create table stock(id int primary key, left_over int check (left_over >= 0));'
      'insert into stock select g, 40+g%9 from generate_series(1,5000) g; create table orders(id uuid primary key, stock int, at timestamptz default now());', 'postgres')
    for i in range(14):
        slow = f' select pg_sleep({c.uniform(.26, .9):.3f});' if i % 3 == 0 else ''
        q(f"insert into orders values ('7c1e{i:04x}-3b5d-4f0a-9d2e-{c.randrange(10**11, 10**12)}', {c.randrange(1, 5000)});" + slow)
        s.wait(.4, 2.6)
    q('insert into orders select id, stock from orders limit 1;')
    s.wait(1, 3)
    q('select * from orders;', 'report')
    s.wait(1, 2)
    less = 'update stock set left_over=left_over-1 where id='
    for t in together(lambda: q(f'begin;\n{less}118;\nselect pg_sleep(1.2);\n{less}902;\ncommit;'), lambda: q(f'begin;\n{less}902;\nselect pg_sleep(1.4);\n{less}118;\ncommit;')):
        t.join()
    s.wait(1, 3)
    q('update stock set left_over=left_over-60 where id=233;')
    for t in together(*[lambda: q('select pg_sleep(4);', 'report')] * 11):
        t.join()
    s.wait(1, 2)
    t = together(lambda: q('select pg_sleep(30);'))[0]
    s.wait(2)
    s.run("kill -9 $(ps | grep 'shop_api shop' | grep -v grep | awk '{print $1}' | head -1)")
    t.join()
    s.wait(5)
    for i in range(5):
        q(f"insert into orders values ('9ad0{i:04x}-3b5d-4f0a-9d2e-{c.randrange(10**11, 10**12)}', 7);")
        s.wait(.5, 2)
    s.stop()


@job
def valkey():
    s = Server('valkey', 'sh', '-c', 'mkdir -p /tmp/a /tmp/b; valkey-server --port 6379 --dir /tmp/a --loglevel verbose --save "12 40" --repl-timeout 8 --maxclients 12 &'
               ' sleep 4; valkey-server --port 6380 --dir /tmp/b --replicaof 127.0.0.1 6379 --save "" & wait', options=['--user', '1000:1000'])
    s.wait(9)
    for i in range(6):
        s.run('valkey-cli', ''.join(f'set order:{i}{j} {s.chance.randrange(10**9)}\n' for j in range(30)))
        s.wait(1, 4)
    s.wait(10)
    s.run('chmod 555 /tmp/a')
    s.run('valkey-cli', ''.join(f'set cart:{j} x\n' for j in range(60)))
    s.wait(16)
    s.run('chmod 755 /tmp/a')
    s.wait(8)
    s.run('pkill -STOP -f :6380')
    s.wait(14)
    s.run('pkill -CONT -f :6380')
    s.wait(5)
    s.run('for k in $(seq 1 18); do (valkey-cli blpop none 3 >/dev/null 2>&1 &) ; done')
    s.wait(7)
    s.run('valkey-cli client kill type normal; valkey-cli shutdown nosave')
    s.wait(6)
    s.stop()


@job
def rabbitmq():
    s = Server('rabbitmq', user='rabbitmq')
    s.wait(8)
    s.run('rabbitmqctl await_startup --timeout 120')

    def r(line, a=1, b=4):
        s.run('rabbitmqctl ' + line)
        s.wait(a, b)
    r('add_vhost shop')
    r('add_user billing Example-1')
    r('set_permissions -p shop billing ".*" ".*" ".*"')
    s.client()
    r('authenticate_user billing wrong')
    r('set_vm_memory_high_watermark absolute 60MB', 7, 11)
    r('set_vm_memory_high_watermark 0.6', 3, 5)
    r("set_policy -p shop short '^mail' '{\"max-length\":100}'")
    r('stop_app')
    r('start_app')
    s.client()
    r('delete_vhost shop')
    s.stop()


@job
def kafka():
    s = Server('kafka')
    s.wait(14)

    def k(tool, more=None):
        return s.run(f'/opt/kafka/bin/kafka-{tool}', more)
    at = '--bootstrap-server localhost:9092 '
    k(f'topics.sh {at} --create --topic payments --partitions 3')
    s.wait(1, 3)
    k(f'topics.sh {at} --create --topic payments --partitions 2')
    k(f'console-producer.sh {at} --topic payments', ''.join(f'{i}\n' for i in range(200)))

    def reader():
        s.run(f'timeout 14 /opt/kafka/bin/kafka-console-consumer.sh {at} --topic payments --group ledger --from-beginning')
    first = together(reader)
    s.wait(4)
    for t in first + together(reader):
        t.join()
    k(f'topics.sh {at} --create --topic refunds --partitions 1 --replication-factor 3')
    s.wait(1, 3)
    k(f'topics.sh {at} --delete --topic payments')
    s.wait(4)
    s.stop(40)


@job
def etcd():
    here = 'http://127.0.0.1:2379'
    s = Server('etcd', 'etcd', '--name=node-1', '--data-dir=/tmp/e', '--quota-backend-bytes=2600000', '--snapshot-count=40',
               f'--advertise-client-urls={here}', f'--listen-client-urls={here}')
    s.wait(5)

    def e(*words):
        s.beside(IMAGE['etcd'], 'etcdctl', '--command-timeout=4s', *words)
        s.wait(1, 3)
    s.client()
    e('member', 'list')
    e('compact', '20')
    e('defrag')
    e('alarm', 'disarm')
    e('move-leader', 'deadbeef')
    e('member', 'add', 'node-2', '--peer-urls=http://127.0.0.1:2480')
    s.wait(9)
    s.stop()


@job
def prometheus():
    s = sh('prometheus', 'cp /given/prometheus-a.yml /tmp/p.yml; exec prometheus --config.file=/tmp/p.yml --storage.tsdb.path=/tmp/d --log.level=debug --web.enable-lifecycle 2>&1')
    s.wait(22)
    s.run('cp /given/prometheus-b.yml /tmp/p.yml')
    s.client('reload')
    s.wait(12)
    s.run('cp /given/prometheus-c.yml /tmp/p.yml')
    s.client('reload')
    s.wait(18)
    s.stop()


@job
def traefik():
    s = sh('traefik', 'mkdir /tmp/c; cp /given/traefik-a.yml /tmp/c/a.yml; exec traefik --entrypoints.web.address=:8000 --providers.file.directory=/tmp/c'
           ' --log.level=DEBUG --accesslog=true --global.checknewversion=false 2>&1')
    s.wait(3)
    t = together(s.client)[0]
    s.wait(20)
    s.run('cp /given/traefik-b.yml /tmp/c/b.yml')
    t.join()
    s.stop()


@job
def caddy():
    s = sh('caddy', 'exec caddy run --config /given/Caddyfile 2>&1')
    s.wait(2)
    s.client()
    s.stop()


@job
def nats():
    s = sh('nats', 'exec nats-server -c /given/nats.conf -DV 2>&1')
    s.wait(2)
    s.client()
    s.stop()


@job
def cassandra():
    s = Server('cassandra', options=['-e', 'MAX_HEAP_SIZE=700M', '-e', 'HEAP_NEWSIZE=120M', '-e', 'CASSANDRA_BROADCAST_RPC_ADDRESS=127.0.0.1', '-e', 'CASSANDRA_LISTEN_ADDRESS=127.0.0.1'])
    s.wait(50)

    def q(text):
        return s.run('cqlsh', text)
    while 'cluster_name' not in q('select cluster_name from system.local;'):
        s.wait(5)
    q("create keyspace shop with replication = {'class':'SimpleStrategy','replication_factor':1};\ncreate table shop.carts (id int, line int, what text, primary key (id, line));")
    s.wait(1, 4)
    q(''.join(f'delete from shop.carts where id = 7 and line = {i};\n' for i in range(1500)))
    q('select * from shop.carts where id = 7;')
    s.wait(1, 4)
    s.run('nodetool flush shop')
    q('create table shop.carts2 (id int primary key);\ndrop table shop.carts2;')
    q("create keyspace old with replication = {'class':'SimpleStrategy','replication_factor':3};")
    s.run('nodetool drain')
    s.wait(3)
    s.stop(40)


@job
def tomcat():
    s = Server('tomcat')
    s.wait(6)
    apps = '/usr/local/tomcat/webapps'
    s.run(f'mkdir -p {apps}/shop; cp /given/tomcat-shop.jsp {apps}/shop/index.jsp')
    s.wait(12)
    s.run(f'cp -r /given/tomcat-billing {apps}/billing')
    s.wait(13)
    s.client()
    s.run(f'cp -r /given/tomcat-old {apps}/old')
    s.wait(13)
    s.run(f'sed -i s/PayServlet/PayServlet2/ {apps}/billing/WEB-INF/web.xml')
    s.wait(13)
    s.stop()


@job
def influxdb():
    s = Server('influxdb', 'influxd', '--log-level=debug', '--reporting-disabled')
    s.wait(6)
    s.run('influx setup -f -u ada -p Example-12 -o shop -b sales -r 1h -t example-token')
    s.client()
    s.stop()


@job
def registry():
    s = Server('registry', options=['-e', 'REGISTRY_LOG_LEVEL=debug', '-e', 'REGISTRY_STORAGE_DELETE_ENABLED=true', '-e', 'OTEL_TRACES_EXPORTER=none'])
    s.wait(3)
    s.client()
    s.stop()


@job
def gitea():
    s = sh('gitea', 'mkdir -p /tmp/g/conf; cp /given/gitea.ini /tmp/g/conf/app.ini; exec gitea web -c /tmp/g/conf/app.ini 2>&1', options=['--user', '1000:1000', '-e', 'HOME=/tmp/g'])
    s.wait(8)
    s.run('gitea admin user create -c /tmp/g/conf/app.ini --username ada --password Example-12 --email ada@example.com --must-change-password=false')
    s.client()
    s.stop()


@job
def victoriametrics():
    s = sh('victoriametrics', 'cp /given/victoriametrics-a.yml /tmp/s.yml; exec /victoria-metrics-prod -storageDataPath=/tmp/v -promscrape.config=/tmp/s.yml'
           ' -promscrape.config.strictParse=true -promscrape.configCheckInterval=6s -retentionPeriod=1d 2>&1')
    s.wait(10)
    s.client()
    s.run('cp /given/victoriametrics-b.yml /tmp/s.yml')
    s.wait(14)
    s.run('cp /given/victoriametrics-a.yml /tmp/s.yml')
    s.wait(9)
    s.stop()


@job
def envoy():
    s = sh('envoy', 'exec envoy -c /given/envoy.yaml --concurrency 1 2>&1')
    s.wait(2)
    s.client()
    s.stop()


@job
def fluentbit():
    s = Server('fluentbit', '-c', '/given/fluentbit.conf')
    s.wait(9)
    s.client()
    s.wait(12)
    s.stop()


@job
def telegraf():
    s = Server('telegraf', 'telegraf', '--config', '/given/telegraf.conf')
    s.wait(14)
    s.client()
    s.wait(9)
    s.stop()


@job
def couchdb():
    s = Server('couchdb', options=['-e', 'COUCHDB_USER=ada', '-e', 'COUCHDB_PASSWORD=Example-12'])
    s.wait(7)
    s.client()
    s.wait(2)
    s.stop()


@job
def activemq():
    s = Server('activemq')
    s.wait(16)
    s.client()
    s.wait(2)
    text = s.run('cat /opt/apache-activemq/data/activemq.log')
    s.stop()
    open(f'{OUT}/activemq.log', 'w').write(text)


@job
def authelia():
    s = sh('authelia', 'sh /given/authelia-users.sh; exec authelia --config /given/authelia.yml 2>&1')
    s.wait(5)
    s.client()
    s.stop()


@job
def wiremock():
    s = Server('wiremock', '--port', '8080', '--verbose', '--disable-banner')
    s.wait(7)
    s.client()
    s.stop()


@job
def rqlite():
    s = Server('rqlite', options=['-e', 'NODE_ID=node-1'])
    s.wait(6)
    s.client()
    s.wait(2)
    s.stop()


@job
def gotify():
    s = Server('gotify')
    s.wait(4)
    s.client()
    s.stop()


@job
def flink():
    s = Server('flink', 'bash', '-c', './bin/jobmanager.sh start-foreground & sleep 9; ./bin/taskmanager.sh start-foreground >/tmp/tm.log 2>&1 & wait', entry='/usr/bin/env')
    s.wait(24)
    f = 'cd /opt/flink; timeout 60 ./bin/flink '
    s.run(f + 'run -d examples/streaming/TopSpeedWindowing.jar')
    s.wait(6, 9)
    s.run(f + 'run -d -p 5 examples/streaming/TopSpeedWindowing.jar')
    s.wait(4, 7)
    s.run('pkill -9 -f TaskManagerRunner')
    s.wait(15)
    s.run(f + "list | grep -oE '[0-9a-f]{32}' | head -1 | xargs ./bin/flink cancel")
    s.wait(4)
    s.stop(30)


@job
def solr():
    s = Server('solr', 'solr-foreground')
    s.wait(14)
    s.client()
    s.stop(30)


@job
def alertmanager():
    s = sh('alertmanager', 'cp /given/alertmanager-a.yml /tmp/a.yml; exec alertmanager --config.file=/tmp/a.yml --storage.path=/tmp/d --log.level=debug --cluster.listen-address= 2>&1')
    s.wait(3)
    t = together(lambda: s.client('alertmanager-page'))[0]
    s.client()
    s.run('cp /given/alertmanager-b.yml /tmp/a.yml')
    s.client('alertmanager-reload')
    t.join()
    s.stop()


if __name__ == '__main__':
    os.makedirs(OUT, exist_ok=True)
    room = threading.Semaphore(6)

    def one(name):
        with room:
            try:
                JOBS[name]()
                clean(name)
                print(name, os.path.getsize(f'{OUT}/{name}.log'), 'bytes', flush=True)
            except Exception as error:
                print(name, 'FAILED', repr(error)[:300], flush=True)
                subprocess.run(['docker', 'stop', '-t', '2', 'logs-' + name], capture_output=True)
    for t in [threading.Thread(target=one, args=(n,)) for n in sys.argv[1:] or list(JOBS)]:
        t.start()
