# OpenAI, December 11, 2024: every service down

You are on call for a shop that runs on Kubernetes.
Your pager: "Customers cannot open the shop."
A teammate, before leaving: "We only shipped a small monitoring tool today. Tests were fine."

The shop's own machines are healthy. Bring it back, then make sure it cannot happen again.

    ./oncall status   what customers see right now
    ./oncall shell    start working
    ./oncall hint     one step closer, noted in your report
    ./oncall done     when you think it is fixed
