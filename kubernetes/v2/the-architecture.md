## the architecture kubernetes

![architecture](static/kubernetes-the-architecture.png)

Master alias Control Plane
* manage cluster with an API and a database
* communicate with clients (cli, lib...)
* need to be in an odd number (raft)
* ensure the we have what we describe

Nodes alia workers (Data Plane)
* manage workloads
* provide compute resources
* sommetimes can scale ($$$, that depends of the cloud provider) autoscaling of pods

Pod
* the unit to manage containers
* composed by one or many containers
* has multiple kind of containers
* containers in a pod have the same system namespaces (127.0.0.1 ...)


## Scheduling: ETCD au container

ETCD:
* distributed key/value store
* raft consensus to select a leader /!\ odd number (raft protocol)
* important for fails or upgrades
* inside or outside the kubernetes cluster
* in production needs to be backup (etcd cli)


* stores all states in the cluster (nodes, configs, pods, secret...)
* never used directly only through the APIServer
* needs performances to have a stable cluster (ssd, network...)

Controller Manager
* controller: process that can handler desirated state & real state & take actions
* collects and pushes informations through the APIServer
* many builtin controllers: node, replicaset, deployment, job...

## Controller reconciler
[reconcile](https://github.com/gianlucam76/kubernetes-controller-tutorial/blob/main/docs/reconciler.md)

Constroller Manager
* additional controllers when we install an operator to manage new resources (Custom Resource Definition)
* 2 kinds of controllers:
    * kube-controller-manager: inside k8s objects
    * cloud-controller-manager: interact with cloud providers (for example: load balancers)

Scheduler
* handles non assignated pods to allocate its to a dedicated node
* 2 mechanisms: filtering vs scoring
    * filtering: capacity, tolerations, affinity, selectors...
    * scoring: load-balacing resources, datase???
* finally choose a node with the best score

* adits the nodeName field of each pod through the APIServer to etcd then kubelet take this action
* takes account of constraints for each pod: best effort, guaranteed, burstable
* can be replace to use your own scheduler
* provides interesting metrics about pod scheduling

kubelet
* constantly checks the APIServer
* when the pod has the same nodeName as its
* takes this action through the container runtime
    * download OCI image
    * manage containers
    * volumes & networks

* during (not only) this step the pod change its status:
    * pending: waiting containers to be up
    * running: container is running
    failed: an error (at the start or when process lauch)
    * succeeded: the process is completed (job)
* kubelet pushs these informations to the APIServer

### Capacity to kubernetes cluster
[cluster-large](https://kubernetes.io/docs/setup/best-practices/cluster-large/)

* No more than 110 pods per node
* No more than 5,000 nodes
* No more than 150,000 total pods
* No more than 300,000 total containers

## imperatif vs declaratif
