Lister tes contextes K8s :
 
`k config gets-contexts`

Utiliser un contexte (= se connecter à un cluster) :
 
k config use-context nom_du_contexte
Afficher le contexte en cours :
 
k config current-context
 
 
Obtenir les credentials de tous les outils du Socle :
ansible-playbook admin-tools/get-credentials.yaml
 
Obtenir les credentials d'un outil spécifique, exemple keycloak :
ansible-playbook admin-tools/get-credentials.yaml -t keycloak

## shell
search file name into folder
`find . -type f -name "knip-report.md"`

## debug reseau
`dig +trace https://keycloak.sdid-hp.cpin.numerique-interieur.com @1.1.1.1`

`nslookup -type=soa https://keycloak.sdid-hp.cpin.numerique-interieur.com`
