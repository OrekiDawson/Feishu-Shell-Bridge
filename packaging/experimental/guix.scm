(define-module (feishu-shell-bridge)
  #:use-module (guix packages) #:use-module (guix git-download)
  #:use-module (guix build-system go)
  #:use-module ((guix licenses) #:prefix license:))
(define-public feishu-shell-bridge
  (package (name "feishu-shell-bridge") (version "0.1.0")
    ;; Local source form is intentionally used for the experimental definition;
    ;; replace with a release tarball hash when publishing to a Guix channel.
    (source (local-file "../../.." #:recursive? #t))
    (build-system go-build-system) (arguments '(#:import-path "github.com/oreki/feishu-shell-bridge"))
    (synopsis "Experimental Feishu Shell Bridge") (description "Feishu to local Shell bridge.") (home-page "https://github.com/oreki/feishu-shell-bridge") (license license:expat)))
