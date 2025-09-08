## the pod & Russian Dolls


What's in what ??
* pod is one many containers in the same contexte
* Pod is the smallest unit in kubernetes
* pod is a box of containers with the same network and the same storage
* pod is one of the most common scaling box (with Horizontal Pod Autoscaling - HPA)

VPA - HPA

apiVersion ?
* to allow compatibilities

metadata ?
* name of the pod, namespaces, labels, annotations

spec ?
* description of each container
* volumes
* network elements

```yaml
apiVersion: v1 # api stable version de kubebernetes
kind: Pod
metadata:
   name: multi-container-pod
spec:
   containers:
   - name: ngnix-container
    image: ngnix:latest
    ports:
    - containerPort: 80
   - name: redis-container
    image: redis:latest
    ports:
    - containerPort: 6379
```

But you'll never create a pod directly ??
* pods are handled by controllers
* deployments, daemonsets and statefulset
* but these controllers not really handle directly: replicaset

oh, what do you say ???

The russian dolls pary

-------------------------------------------------------------------
| * Deployment or StatefulSet or Daemonset (more functionnalities) |
|  -----------------------------------------------------------------
|  | * Replicaset (ensure the number of running pods)              |
|  |  --------------------------------------------------------------
|  |  | * Pod                                                      |
|  |  | ------------------------------------------------------------
|  |  | | * Cgroups & Namespaces (partage Network & Volumes)       |
|  |  | | ----------------------------------------------------------
|  |  | |    * Container1                                          |
|  |  | |    * Container2                                          |
|  |  | ------------------------------------------------------------
|  |  --------------------------------------------------------------
|  -----------------------------------------------------------------
--------------------------------------------------------------------

```yaml
apiVersion: apps/v1
kind: Deployment
metadata: # Deployement
    name: example-deployment
spec:
    strategy:
        type: RollingUpdate
        rollingUpdate:
            maxSurge: 1
            maxUnavailable: 1
    replicas: 3 # Replicaset
    selector: 
        matchLabels:
            app: my-app
    template: # Pod
        metadata: 
            labels:
                app: my-app
        spec:
            containers: # Container(s)
            - name: my-container
              image: ngnix:1.21
              ports:
              - containerPort: 8080
```

## Pods : les multi-conteneurs (sidecars, adapters, ambassadors...)

Different use cases (patterns): without init/stop
* sidecar
* adapter
* ambassador

Easy to extend original process capabilities

https://kubernetes.io/blog/2015/06/the-distributed-system-toolkit-patterns/

### Sidecar: extends abilities of a another container
[source](https://kubernetes.io/blog/2015/06/the-distributed-system-toolkit-patterns/#example-1-sidecar-containers)

* example: logs, monitoring

Pod
Container1 -> Shared Volumes -> COntainer2
Nginx         /var/log/nginx.   Fluentbit
Access.log                      access.log

### adapter: normalisation, simplify, transformation
[source](https://kubernetes.io/blog/2015/06/the-distributed-system-toolkit-patterns/#example-3-adapter-containers)
* example: monitoring
Pod
Container1   <-   Container2
Data access.      Simplify / filter output

### ambassador: authentication, proxification ...
[source](https://kubernetes.io/blog/2015/06/the-distributed-system-toolkit-patterns/#example-2-ambassador-containers)
* example: proxy, tls end to end...
Pod
Container1 <- Container2
App server    HTTPS


## Demo
```shell
kubectl run demo1 --image=nginx --dry-run=client -o yaml
apiVersion: v1
kind: Pod
metadata:
  creationTimestamp: null
  labels:
    run: demo1
  name: demo1
spec:
  containers:
  - image: nginx
    name: demo1
    resources: {}
  dnsPolicy: ClusterFirst
  restartPolicy: Always
status: {}
```
***pod-1***
```yaml
apiVersion: v1
kind: Pod
metadata:
  name: nginx-with-downloader
spec:
  containers:
  - name: downloader
    image: busybox
    command: ['sh', '-c', 'sleep 30s && wget -O /usr/share/nginx/html/index.html https://raw.githubusercontent.com/Semantic-Org/example-github/refs/heads/master/index.html']
    volumeMounts:
    - name: shared-data
      mountPath: /usr/share/nginx/html
  - name: nginx
    image: nginx
    ports:
    - containerPort: 80
    volumeMounts:
    - name: shared-data
      mountPath: /usr/share/nginx/html
  volumes:
  - name: shared-data
    emptyDir: {}
```

***pod-2***
```yaml
apiVersion: v1
kind: Pod
metadata:
  name: nginx-with-downloader
spec:
  containers:
  - name: updater
    image: busybox
    command: ['sh', '-c', 'i=0; while true; do i=$((i+1)); echo "Counter: $i" > /usr/share/nginx/html/index.html; sleep 1; done']
    volumeMounts:
    - name: shared-data
      mountPath: /usr/share/nginx/html
  - name: nginx
    image: nginx
    ports:
    - containerPort: 80
    volumeMounts:
    - name: shared-data
      mountPath: /usr/share/nginx/html
  volumes:
  - name: shared-data
    emptyDir: {}
```

***pod-3***
```yaml
apiVersion: v1
kind: Pod
metadata:
  name: nginx-with-downloader
spec:
  containers:
  - name: updater
    image: busybox
    command: ['sh', '-c', 'i=0; while true; do i=$((i+1)); echo "$ENVIRONMENT - Counter: $i" > /usr/share/nginx/html/index.html; sleep 1; done']
    env:
    - name: ENVIRONMENT
      value: "production"
    volumeMounts:
    - name: shared-data
      mountPath: /usr/share/nginx/html
  - name: nginx
    image: nginx
    ports:
    - containerPort: 80
    volumeMounts:
    - name: shared-data
      mountPath: /usr/share/nginx/html
  volumes:
  - name: shared-data
    emptyDir: {}
```

## les Status (crashloop, running, completed...)
[podStatus](https://github.com/kubernetes/kubernetes/blob/master/pkg/apis/core/types.go#L3100)

```go
// PodPhase is a label for the condition of a pod at the current time.
type PodPhase string

// These are the valid statuses of pods.
const (
	// PodPending means the pod has been accepted by the system, but one or more of the containers
	// has not been started. This includes time before being bound to a node, as well as time spent
	// pulling images onto the host.
	PodPending PodPhase = "Pending"
	// PodRunning means the pod has been bound to a node and all of the containers have been started.
	// At least one container is still running or is in the process of being restarted.
	PodRunning PodPhase = "Running"
	// PodSucceeded means that all containers in the pod have voluntarily terminated
	// with a container exit code of 0, and the system is not going to restart any of these containers.
	PodSucceeded PodPhase = "Succeeded"
	// PodFailed means that all containers in the pod have terminated, and at least one container has
	// terminated in a failure (exited with a non-zero exit code or was stopped by the system).
	PodFailed PodPhase = "Failed"
	// PodUnknown means that for some reason the state of the pod could not be obtained, typically due
	// to an error in communicating with the host of the pod.
	// Deprecated in v1.21: It isn't being set since 2015 (74da3b14b0c0f658b3bb8d2def5094686d0e9095)
	PodUnknown PodPhase = "Unknown"
)
```

k get po $NAME -n $NAMESPACE -o yaml
OR
k describe po $NAME -n $NAMESPACE
```yaml
Conditions:
  Type                        Status
  PodReadyToStartContainers   True 
  Initialized                 True 
  Ready                       True 
  ContainersReady             True 
  PodScheduled                True
```
