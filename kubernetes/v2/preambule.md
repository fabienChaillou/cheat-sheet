Emulation (hypervisor virtualisation) pour l'alocation de resource

Allocation > cgroups
Isolation > namespaces (8 namespace pour la containerisation)

Docker Container Runtim (comme Krio)
Docker CLI > Docker Engine (Container runtime haut niveau) > Containerd (Container runtime haut niveau) > RunC (Container runtime bas niveau => OCI) > Cgroupe & namespace

RunC
* low level container runtime
* implement the OCI model
* allow to run and manage of a container
* eg: no image management ...


Containerd
* high level container runtime
* add functionalities on the top of RunC
* image management, part of network, volumes ...

Docker Engine
* high level container runtime
* add functionalities on the top of containerd
* allow to manage easily images, containers, networks, volumes

Current tacks
* build/upgrade images
* run containers
* set and mount an environment
* debug or troubleshoot it

But: We want to work in production at scale !!

Needs
* clustering (many servers)
* orchestrate (descriptive mode => Dekerfile)
* scaling (adpt to the workload)
* autohealing (easy to manage)

declaratif vs Imperatif
