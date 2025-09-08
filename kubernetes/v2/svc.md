Purposes of a service ?
* solve the pod ip problem > dynamic IPs ??!! (healthy, scaling...)
* allows: stable communication, load-balancing, scalability
* allows the port mapping (docker expose like)
* ensure a port of the networking in your k8s cluster
* provides an internal IP and an internal dns name
  (XXX.<namespace>.svc.<cluster-domaine>) dns redirection

Les CIDR (Classeless Inter-Domain Routing)
* IP range 10.100.0.0/16 = 65536
*  2 CIDR in kuberntes:
    * pod CIDR
    * service CIDR

Example 
* kubectl create deployment hello --image paulbouwer/hello-kubernetes:1.8
* kubectl expose deployment hello --port=8080
* kubectl scale deployment hello --replicas=10

Service = LoadBalancer TCP / UDP / SCTP
* usually used for TCP
* UDP only for kind loadbalancer

In a declarative mode
* kubectl create service clusterIP hello --tcp=8080:8080 --dry-run=client -o yaml
* Waring: name of the service must be equal to the deploy name

* kubectl create service nodeport hello --tcp=8080:8080
