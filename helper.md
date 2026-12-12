## helper shell

### remove file into folders
`find . -name "*.hash" | xargs rm`

### filter with tree
`tree -I "*.json|*.csv"`

## boot key
```shell
diskutil list

diskutil unmountDisk force /dev/disk4 && sudo dd if=~/Downloads/bazzite-deck-stable.iso of=/dev/rdisk4 bs=4m status=progress

diskutil eject /dev/disk4
```

## network and find
## shell
search file name into folder
`find . -type f -name "knip-report.md"`

## debug reseau
`dig +trace https://keycloak.sdid-hp.cpin.numerique-interieur.com @1.1.1.1`

`nslookup -type=soa https://keycloak.sdid-hp.cpin.numerique-interieur.com`
