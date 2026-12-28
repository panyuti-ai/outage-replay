# Reddit, March 14, 2023: the upgrade that went fine

You are on call for a shop that runs on Kubernetes.
Your pager: "Customers cannot open the shop. All of them."
A teammate: "We just finished the Kubernetes upgrade. It said success, and every machine is Ready."

Kubernetes looks healthy too. Bring the shop back, then make sure the next upgrade cannot do this again.

    ./oncall status   what customers see right now
    ./oncall shell    start working
    ./oncall hint     one step closer, noted in your report
    ./oncall done     when you think it is fixed
