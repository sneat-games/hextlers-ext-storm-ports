# specscore:implements feature/storm-ports#req:closed-ports
def propose(roll, price):
    if roll == "7" and price == "port":
        return "closed"
    return "open"

# The game asks this whenever it works out trade prices. The roll stays on the
# table until the turn ends, so there is nothing to remember. Players see the
# reason beside the ports.
def ports(facts):
    if propose(str(facts["roll"]), "port") == "closed":
        return "Closed this turn"
    return None
