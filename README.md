# Simple port knock utulity

This simple utility will send multiple TCP SYN packets - in order they were given - for up to 9 ports.
* Pass an `IP` address or an `FQDN`
* Flags `-4` and `-6` are only used for `FQDN` resolution. Ignored for passing `IP` address.
* If you do not specify `-4` nor `-6`, the default for `FQDN` resolution is `IPv4`.
* If you pass `IP` address directly, flags `-4` and `-6` have no meaning.

## Usage

```
% ./goportknock -h
Usage of ./goportknock:
  -4	Force IPv4 DNS resolution
  -6	Force IPv6 DNS resolution
  -timeout duration
    	Connection timeout (default 300ms)
  -tries int
    	Number of retries per port (default 2)

% ./goportknock -6 www.google.com 80 443

```

## Compilation

`go build`
