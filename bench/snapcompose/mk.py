# mk.py OUT_DIR (task #1003, composable snapshots): writes the fixed test set: two documents and 20 questions
# that each need one fact from each document. Document A says who leads each of 60 depots; document B gives each
# of 90 people a city and a desk extension. A question: "What is the desk extension of the person who leads depot
# X?" (A names the person, B the extension). Everything comes from a fixed seed, so the files are the same every
# time; names are made up. Writes doc-a.txt, doc-b.txt, questions.jsonl ({"id", "question", "answer", "leader"}).
# python3 -I mk.py data
import json, os, random, sys
out = sys.argv[1]
os.makedirs(out, exist_ok=True)
r = random.Random(1003)
first = ["Sofia", "Liam", "Noor", "Mateo", "Ingrid", "Kenji", "Amara", "Tomas", "Leila", "Oskar", "Priya", "Dario", "Hana", "Felix", "Zainab",
         "Milan", "Greta", "Idris", "Yuki", "Rafael", "Selma", "Anders", "Chidi", "Marta", "Pavel", "Elif", "Jonas", "Ayaka", "Nadia", "Bruno"]
last = ["Rossi", "Okafor", "Lindqvist", "Haddad", "Tanaka", "Novak", "Castillo", "Mbeki", "Kowalski", "Andersen", "Sharma", "Petrov",
        "Yilmaz", "Fontaine", "Nakamura", "Oduya", "Bergstrom", "Kaplan", "Moreau", "Zielinski"]
depots = ["Orchard", "Harbor", "Quarry", "Meadow", "Summit", "Lantern", "Cedar", "Granite", "Willow", "Beacon", "Foundry", "Juniper", "Marsh",
          "Copper", "Ridge", "Saffron", "Tundra", "Vale", "Ember", "Glacier", "Thistle", "Pier", "Canyon", "Birch", "Slate", "Heron", "Dune",
          "Larch", "Mill", "Otter", "Prairie", "Reef", "Spruce", "Terrace", "Umber", "Vista", "Wharf", "Yarrow", "Zenith", "Alder", "Basalt",
          "Cove", "Delta", "Estuary", "Fjord", "Grove", "Heath", "Islet", "Jetty", "Knoll", "Lagoon", "Moor", "Nook", "Oasis", "Plateau",
          "Quay", "Ravine", "Steppe", "Tarn", "Upland"]
cities = ["Bergen", "Lyon", "Porto", "Graz", "Tartu", "Split", "Gdansk", "Cork", "Aarhus", "Bilbao", "Turku", "Leipzig"]
people = [f + " " + l for f in first for l in last]
r.shuffle(people)
people = people[:90]
leaders = people[:60]
ext = r.sample(range(2000, 9000), 90)
a = ["Depot register, internal. Each depot has one lead; site codes are for the freight system only.", ""]
for i, d in enumerate(depots):
    code = d[:3].upper() + "-" + str(r.randint(100, 999))
    a.append("Depot %s (site code %s) is led by %s. It opened in %d and handles %s freight." % (d, code, leaders[i], r.randint(1988, 2019), r.choice(["cold", "bulk", "parcel", "rail", "timber"])))
order = list(range(90))
r.shuffle(order)
b = ["Staff directory, internal. Extensions are four digits; cities are where a person's desk is.", ""]
for j in order:
    b.append("%s works from %s; desk extension %d; joined in %d." % (people[j], r.choice(cities), ext[j], r.randint(1995, 2024)))
open(os.path.join(out, "doc-a.txt"), "w").write("\n".join(a) + "\n")
open(os.path.join(out, "doc-b.txt"), "w").write("\n".join(b) + "\n")
picks = r.sample(range(60), 20)
with open(os.path.join(out, "questions.jsonl"), "w") as f:
    for n, i in enumerate(picks):
        f.write(json.dumps({"id": "two-%02d" % (n + 1), "question": "What is the desk extension of the person who leads depot %s? Answer with the four digits only on the last line, after 'ANSWER:'." % depots[i],
                            "answer": str(ext[i]), "leader": leaders[i]}) + "\n")
print("depots", len(depots), "people", len(people), "questions", len(picks))
