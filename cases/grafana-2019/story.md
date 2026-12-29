# Grafana Labs, July 19, 2019: a big new customer

You are on call for a shop that runs on Kubernetes.
Your pager: "Customers cannot place orders."
A teammate: "All I did was open stores for a big new customer, in their own namespace. Theirs run fine. I never touched ours."

An order counts once 2 of our 3 stores have it. Partners send orders too, and they keep whatever does not get through.
Two spare machines are switched off: `docker start oncall-worker4` turns one on. In real life that costs money every hour.
Bring the shop back, then make sure the next big customer cannot do this again.

    ./oncall status   what customers see right now
    ./oncall shell    start working
    ./oncall hint     one step closer, noted in your report
    ./oncall done     when you think it is fixed
