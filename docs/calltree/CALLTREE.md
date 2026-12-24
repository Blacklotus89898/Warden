# Call tree

Edges: solid = resolved, `?` = guessed by name, `??` = ambiguous, grey = unresolved or library.

| Entry point | Functions | Cut off |
|---|---:|---:|
| [`cmd/warden-demo/main.go::main`](#cmdwarden-demomaingomain) | 80 | 69 |
| [`cmd/warden-fixcheck/main.go::main`](#cmdwarden-fixcheckmaingomain) | 19 | 0 |
| [`main.go::main`](#maingomain) | 80 | 76 |

## `cmd/warden-demo/main.go::main`

80 functions, 159 calls, 69 cut off by limits

```mermaid
flowchart LR
  subgraph g0["cmd/warden-demo/main.go"]
    n0["main<br/><small>cmd/warden-demo/main.go:41</small>"]
    n1["fail<br/><small>cmd/warden-demo/main.go:155</small>"]
    n2["seed<br/><small>cmd/warden-demo/main.go:100</small>"]
  end
  subgraph g1["internal/demo/demo.go"]
    n3["Credentials<br/><small>internal/demo/demo.go:559</small>"]
    n4["New<br/><small>internal/demo/demo.go:66</small>"]
    n65["Source.GetJSON<br/><small>internal/demo/demo.go:83</small>"]
    n66["Source.Query<br/><small>internal/demo/demo.go:375</small>"]
    n73["Source.QueryRange<br/><small>internal/demo/demo.go:454</small>"]
  end
  subgraph g2["internal/demo/kb.go"]
    n5["WriteKB<br/><small>internal/demo/kb.go:18</small>"]
  end
  subgraph g3["internal/journal/journal.go"]
    n6["Open<br/><small>internal/journal/journal.go:55</small>"]
    n10["Journal.ByRef<br/><small>internal/journal/journal.go:116</small>"]
    n11["Journal.Counts<br/><small>internal/journal/journal.go:129</small>"]
    n12["Journal.List<br/><small>internal/journal/journal.go:101</small>"]
    n24["Journal.query<br/><small>internal/journal/journal.go:147</small>"]
    n38["Journal.Append<br/><small>internal/journal/journal.go:74</small>"]
    n39["Journal.Claim<br/><small>internal/journal/journal.go:92</small>"]
    n40["Journal.CountSince<br/><small>internal/journal/journal.go:121</small>"]
  end
  subgraph g4["internal/server/server.go"]
    n7["Server.Routes<br/><small>internal/server/server.go:399</small>"]
    n8["Server.Start<br/><small>internal/server/server.go:155</small>"]
    n15["Server.Accept<br/><small>internal/server/server.go:214</small>"]
    n16["Server.historyJSON<br/><small>internal/server/server.go:617</small>"]
    n17["Server.mapJSON<br/><small>internal/server/server.go:555</small>"]
    n18["Server.servicesJSON<br/><small>internal/server/server.go:590</small>"]
    n19["writeJSON<br/><small>internal/server/server.go:644</small>"]
    n21["Server.investigate<br/><small>internal/server/server.go:249</small>"]
    n35["Server.now<br/><small>internal/server/server.go:200</small>"]
    n41["Server.cap<br/><small>internal/server/server.go:193</small>"]
    n42["Server.skip<br/><small>internal/server/server.go:207</small>"]
    n43["newID<br/><small>internal/server/server.go:187</small>"]
    n56["Server.digestActions<br/><small>internal/server/server.go:381</small>"]
    n57["Server.hold<br/><small>internal/server/server.go:285</small>"]
    n58["Server.send<br/><small>internal/server/server.go:345</small>"]
    n59["groupKey<br/><small>internal/server/server.go:276</small>"]
  end
  subgraph g5["internal/alert/alert.go"]
    n9["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n36["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n52["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g6["internal/server/console.go"]
    n13["Server.consoleRoutes<br/><small>internal/server/console.go:46</small>"]
    n14["Server.credMetrics<br/><small>internal/server/console.go:426</small>"]
    n29["Server.handleDiagnosis<br/><small>internal/server/console.go:379</small>"]
    n30["Server.handleInvestigate<br/><small>internal/server/console.go:310</small>"]
    n31["Server.investigationRows<br/><small>internal/server/console.go:272</small>"]
    n32["Server.signInRequired<br/><small>internal/server/console.go:230</small>"]
    n33["Server.user<br/><small>internal/server/console.go:208</small>"]
    n34["Server.withFixOutcomes<br/><small>internal/server/console.go:447</small>"]
    n76["Server.writeGuard<br/><small>internal/server/console.go:242</small>"]
    n77["validName<br/><small>internal/server/console.go:411</small>"]
    n79["trimUser<br/><small>internal/server/console.go:232</small>"]
  end
  subgraph g7["internal/fixer/fixer.go"]
    n20["Fixer.Poll<br/><small>internal/fixer/fixer.go:440</small>"]
    n49["Fixer.load<br/><small>internal/fixer/fixer.go:143</small>"]
    n50["Fixer.now<br/><small>internal/fixer/fixer.go:118</small>"]
    n53["Fixer.Handle<br/><small>internal/fixer/fixer.go:179</small>"]
  end
  subgraph g8["internal/server/summary.go"]
    n22["Server.summaryLoop<br/><small>internal/server/summary.go:66</small>"]
    n23["Summary.enabled<br/><small>internal/server/summary.go:32</small>"]
    n60["Server.SendSummary<br/><small>internal/server/summary.go:83</small>"]
    n61["Summary.next<br/><small>internal/server/summary.go:57</small>"]
  end
  subgraph g9["internal/console/console.go"]
    n25["Console.Blast<br/><small>internal/console/console.go:423</small>"]
    n26["Console.Timeline<br/><small>internal/console/console.go:117</small>"]
    n27["Console.Traffic<br/><small>internal/console/console.go:351</small>"]
    n62["BlastQueries<br/><small>internal/console/console.go:410</small>"]
    n63["ValidNamespace<br/><small>internal/console/console.go:79</small>"]
    n64["clean<br/><small>internal/console/console.go:112</small>"]
    n69["Console.journalEntries<br/><small>internal/console/console.go:235</small>"]
    n70["Console.now<br/><small>internal/console/console.go:68</small>"]
    n71["short<br/><small>internal/console/console.go:105</small>"]
    n72["TrafficQueries<br/><small>internal/console/console.go:329</small>"]
  end
  subgraph g10["internal/creds/creds.go"]
    n28["Schedule<br/><small>internal/creds/creds.go:90</small>"]
  end
  subgraph g11["internal/fix/fix.go"]
    n37["Proposal.Key<br/><small>internal/fix/fix.go:48</small>"]
  end
  subgraph g12["internal/services/history.go"]
    n44["Builder.History<br/><small>internal/services/history.go:63</small>"]
  end
  subgraph g13["internal/statusmap/statusmap.go"]
    n45["Builder.Build<br/><small>internal/statusmap/statusmap.go:177</small>"]
    n46["Map.Attach<br/><small>internal/statusmap/statusmap.go:483</small>"]
  end
  subgraph g14["internal/services/services.go"]
    n47["Builder.Build<br/><small>internal/services/services.go:160</small>"]
  end
  subgraph g15["internal/demo/github.go"]
    n48["GitHub.PR<br/><small>internal/demo/github.go:78</small>"]
  end
  subgraph g16["internal/gh/gh.go"]
    n51["Client.PR<br/><small>internal/gh/gh.go:228</small>"]
  end
  subgraph g17["internal/investigate/digest.go"]
    n54["Bundle.Digest<br/><small>internal/investigate/digest.go:17</small>"]
  end
  subgraph g18["internal/investigate/investigate.go"]
    n55["Investigator.Run<br/><small>internal/investigate/investigate.go:143</small>"]
  end
  subgraph g19["internal/kube/kube.go"]
    n67["Client.GetJSON<br/><small>internal/kube/kube.go:124</small>"]
  end
  subgraph g20["internal/vm/vm.go"]
    n68["Client.Query<br/><small>internal/vm/vm.go:31</small>"]
    n74["Client.QueryRange<br/><small>internal/vm/vm.go:82</small>"]
  end
  subgraph g21["internal/redact/redact.go"]
    n75["String<br/><small>internal/redact/redact.go:22</small>"]
  end
  subgraph g22["internal/authjwt/authjwt.go"]
    n78["Verifier.Verify<br/><small>internal/authjwt/authjwt.go:88</small>"]
  end
  n0 --> n1
  n0 --> n2
  n0 --> n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
  n0 --> n7
  n0 --> n8
  n7 -.->|?| n9
  n7 --> n10
  n7 --> n11
  n7 --> n12
  n7 --> n13
  n7 --> n14
  n7 --> n15
  n7 --> n16
  n7 --> n17
  n7 --> n18
  n7 --> n19
  n8 -.->|?| n20
  n8 --> n21
  n8 --> n22
  n8 --> n23
  n10 --> n24
  n12 --> n24
  n13 --> n25
  n13 --> n26
  n13 --> n27
  n13 --> n28
  n13 --> n10
  n13 -.->|registers| n29
  n13 -.->|registers| n30
  n13 --> n31
  n13 --> n32
  n13 --> n33
  n13 --> n34
  n13 --> n35
  n13 --> n18
  n13 --> n19
  n14 --> n28
  n14 --> n35
  n15 -.->|??| n36
  n15 -.->|??| n37
  n15 --> n38
  n15 --> n39
  n15 --> n40
  n15 --> n41
  n15 --> n35
  n15 --> n42
  n15 --> n43
  n16 --> n44
  n17 --> n9
  n17 --> n12
  n17 --> n45
  n17 -.->|?| n46
  n18 --> n47
  n20 -.->|??| n48
  n20 --> n49
  n20 --> n50
  n20 -.->|??| n51
  n20 -.->|?| n38
  n21 --> n9
  n21 --> n52
  n21 -.->|?| n53
  n21 -.->|?| n54
  n21 -.->|?| n55
  n21 --> n38
  n21 --> n56
  n21 --> n57
  n21 --> n35
  n21 --> n58
  n21 --> n59
  n22 --> n40
  n22 --> n35
  n22 --> n60
  n22 --> n61
  n25 --> n62
  n25 --> n63
  n25 --> n64
  n25 -.->|??| n65
  n25 -.->|??| n66
  n25 -.->|??| n67
  n25 -.->|??| n68
  n26 --> n69
  n26 --> n70
  n26 --> n63
  n26 --> n64
  n26 --> n71
  n26 -.->|??| n65
  n26 -.->|??| n67
  n27 --> n70
  n27 --> n72
  n27 --> n63
  n27 --> n64
  n27 -.->|??| n73
  n27 -.->|??| n74
  n29 --> n38
  n29 --> n10
  n29 --> n75
  n29 --> n76
  n29 --> n19
  n30 -.->|?| n55
  n30 --> n38
  n30 --> n40
  n30 --> n76
  n30 --> n77
  n30 --> n41
  n30 --> n35
  n30 --> n43
  n30 --> n19
  n31 --> n9
  n31 --> n12
  n33 --> n78
  n33 --> n79
  n34 --> n12
  n36 --> n9
  n36 --> n52
  n42 --> n36
  n42 --> n9
  n42 --> n52
  n42 --> n38
  n44 -.->|??| n73
  n44 -.->|??| n74
  n45 -.->|??| n52
  n45 -.->|??| n65
  n45 -.->|??| n66
  n45 -.->|??| n67
  n45 -.->|??| n68
  n47 -.->|??| n65
  n47 -.->|??| n66
  n47 -.->|??| n67
  n47 -.->|??| n68
  n49 --> n50
  n53 --> n50
  n53 -.->|?| n38
  n53 --> n75
  n54 -.->|?| n9
  n54 --> n75
  n55 --> n52
  n55 --> n75
  n56 --> n63
  n57 --> n9
  n57 --> n38
  n57 --> n75
  n57 --> n35
  n57 --> n58
  n57 --> n59
  n57 --> n45
  n58 --> n38
  n58 --> n40
  n58 --> n41
  n58 --> n35
  n59 --> n9
  n60 --> n38
  n64 --> n75
  n69 --> n64
  n69 -.->|?| n12
  n76 --> n32
  n76 --> n33
  t0["+2 more"]:::faint
  n44 -.- t0
  t1["+9 more"]:::faint
  n45 -.- t1
  t2["+9 more"]:::faint
  n47 -.- t2
  t3["+2 more"]:::faint
  n51 -.- t3
  t4["+2 more"]:::faint
  n53 -.- t4
  t5["+5 more"]:::faint
  n54 -.- t5
  t6["+16 more"]:::faint
  n55 -.- t6
  t7["+2 more"]:::faint
  n56 -.- t7
  t8["+2 more"]:::faint
  n57 -.- t8
  t9["+2 more"]:::faint
  n58 -.- t9
  t10["+2 more"]:::faint
  n60 -.- t10
  t11["+1 more"]:::faint
  n64 -.- t11
  t12["+1 more"]:::faint
  n65 -.- t12
  t13["+4 more"]:::faint
  n66 -.- t13
  t14["+1 more"]:::faint
  n67 -.- t14
  t15["+2 more"]:::faint
  n69 -.- t15
  t16["+3 more"]:::faint
  n73 -.- t16
  t17["+4 more"]:::faint
  n78 -.- t17
  classDef faint fill:#eee,stroke:#bbb,color:#777
```

## `cmd/warden-fixcheck/main.go::main`

19 functions, 23 calls

```mermaid
flowchart LR
  subgraph g0["cmd/warden-fixcheck/main.go"]
    n0["main<br/><small>cmd/warden-fixcheck/main.go:21</small>"]
    n1["run<br/><small>cmd/warden-fixcheck/main.go:23</small>"]
  end
  subgraph g1["internal/fix/check.go"]
    n2["Check<br/><small>internal/fix/check.go:23</small>"]
    n4["diff<br/><small>internal/fix/check.go:91</small>"]
    n5["imageRepo<br/><small>internal/fix/check.go:163</small>"]
    n6["kindOf<br/><small>internal/fix/check.go:127</small>"]
    n16["containerAt<br/><small>internal/fix/check.go:147</small>"]
  end
  subgraph g2["internal/fix/rules.go"]
    n3["ParseRules<br/><small>internal/fix/rules.go:31</small>"]
    n14["Rule.CeilingMi<br/><small>internal/fix/rules.go:65</small>"]
    n15["Rules.Match<br/><small>internal/fix/rules.go:52</small>"]
  end
  subgraph g3["internal/fix/manifest.go"]
    n7["docNamespace<br/><small>internal/fix/manifest.go:68</small>"]
    n8["documents<br/><small>internal/fix/manifest.go:16</small>"]
    n9["scalar<br/><small>internal/fix/manifest.go:48</small>"]
    n10["splice<br/><small>internal/fix/manifest.go:190</small>"]
    n17["folderNamespace<br/><small>internal/fix/manifest.go:60</small>"]
    n18["get<br/><small>internal/fix/manifest.go:36</small>"]
  end
  subgraph g4["internal/fix/propose_test.go"]
    n11["ceil<br/><small>internal/fix/propose_test.go:14</small>"]
  end
  subgraph g5["internal/fix/quantity.go"]
    n12["FormatMi<br/><small>internal/fix/quantity.go:50</small>"]
    n13["ParseMi<br/><small>internal/fix/quantity.go:22</small>"]
  end
  n0 --> n1
  n1 --> n2
  n1 --> n3
  n2 --> n4
  n2 --> n5
  n2 --> n6
  n2 --> n7
  n2 --> n8
  n2 --> n9
  n2 --> n10
  n2 -.->|registers| n11
  n2 --> n12
  n2 --> n13
  n2 -.->|?| n14
  n2 --> n15
  n3 --> n13
  n4 --> n16
  n4 --> n4
  n7 --> n17
  n7 --> n9
  n9 --> n18
  n14 --> n13
  n16 --> n18
  classDef faint fill:#eee,stroke:#bbb,color:#777
```

## `main.go::main`

80 functions, 155 calls, 76 cut off by limits

```mermaid
flowchart LR
  subgraph g0["main.go"]
    n0["main<br/><small>main.go:43</small>"]
    n11["envOr<br/><small>main.go:183</small>"]
    n12["fixerFromEnv<br/><small>main.go:193</small>"]
  end
  subgraph g1["internal/creds/creds.go"]
    n1["Load<br/><small>internal/creds/creds.go:49</small>"]
    n13["Parse<br/><small>internal/creds/creds.go:58</small>"]
    n35["Schedule<br/><small>internal/creds/creds.go:90</small>"]
  end
  subgraph g2["internal/fix/quantity.go"]
    n2["ParseMi<br/><small>internal/fix/quantity.go:22</small>"]
  end
  subgraph g3["internal/journal/journal.go"]
    n3["Journal.Append<br/><small>internal/journal/journal.go:74</small>"]
    n4["Open<br/><small>internal/journal/journal.go:55</small>"]
    n17["Journal.ByRef<br/><small>internal/journal/journal.go:116</small>"]
    n18["Journal.Counts<br/><small>internal/journal/journal.go:129</small>"]
    n19["Journal.List<br/><small>internal/journal/journal.go:101</small>"]
    n31["Journal.query<br/><small>internal/journal/journal.go:147</small>"]
    n45["Journal.Claim<br/><small>internal/journal/journal.go:92</small>"]
    n46["Journal.CountSince<br/><small>internal/journal/journal.go:121</small>"]
  end
  subgraph g4["internal/journal/snapshot.go"]
    n5["SnapshotFile<br/><small>internal/journal/snapshot.go:19</small>"]
    n14["checkCopy<br/><small>internal/journal/snapshot.go:59</small>"]
    n15["readOnlyURI<br/><small>internal/journal/snapshot.go:49</small>"]
  end
  subgraph g5["internal/kube/kube.go"]
    n6["InCluster<br/><small>internal/kube/kube.go:62</small>"]
    n73["Client.GetJSON<br/><small>internal/kube/kube.go:124</small>"]
  end
  subgraph g6["internal/server/server.go"]
    n7["Server.InvestigationURL<br/><small>internal/server/server.go:364</small>"]
    n8["Server.Routes<br/><small>internal/server/server.go:399</small>"]
    n9["Server.Start<br/><small>internal/server/server.go:155</small>"]
    n22["Server.Accept<br/><small>internal/server/server.go:214</small>"]
    n23["Server.historyJSON<br/><small>internal/server/server.go:617</small>"]
    n24["Server.mapJSON<br/><small>internal/server/server.go:555</small>"]
    n25["Server.servicesJSON<br/><small>internal/server/server.go:590</small>"]
    n26["writeJSON<br/><small>internal/server/server.go:644</small>"]
    n28["Server.investigate<br/><small>internal/server/server.go:249</small>"]
    n42["Server.now<br/><small>internal/server/server.go:200</small>"]
    n47["Server.cap<br/><small>internal/server/server.go:193</small>"]
    n48["Server.skip<br/><small>internal/server/server.go:207</small>"]
    n49["newID<br/><small>internal/server/server.go:187</small>"]
    n62["Server.digestActions<br/><small>internal/server/server.go:381</small>"]
    n63["Server.hold<br/><small>internal/server/server.go:285</small>"]
    n64["Server.send<br/><small>internal/server/server.go:345</small>"]
    n65["groupKey<br/><small>internal/server/server.go:276</small>"]
  end
  subgraph g7["internal/server/summary.go"]
    n10["ParseSummaryAt<br/><small>internal/server/summary.go:35</small>"]
    n29["Server.summaryLoop<br/><small>internal/server/summary.go:66</small>"]
    n30["Summary.enabled<br/><small>internal/server/summary.go:32</small>"]
    n66["Server.SendSummary<br/><small>internal/server/summary.go:83</small>"]
    n67["Summary.next<br/><small>internal/server/summary.go:57</small>"]
  end
  subgraph g8["internal/alert/alert.go"]
    n16["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n43["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n58["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g9["internal/server/console.go"]
    n20["Server.consoleRoutes<br/><small>internal/server/console.go:46</small>"]
    n21["Server.credMetrics<br/><small>internal/server/console.go:426</small>"]
    n36["Server.handleDiagnosis<br/><small>internal/server/console.go:379</small>"]
    n37["Server.handleInvestigate<br/><small>internal/server/console.go:310</small>"]
    n38["Server.investigationRows<br/><small>internal/server/console.go:272</small>"]
    n39["Server.signInRequired<br/><small>internal/server/console.go:230</small>"]
    n40["Server.user<br/><small>internal/server/console.go:208</small>"]
    n41["Server.withFixOutcomes<br/><small>internal/server/console.go:447</small>"]
  end
  subgraph g10["internal/fixer/fixer.go"]
    n27["Fixer.Poll<br/><small>internal/fixer/fixer.go:440</small>"]
    n55["Fixer.load<br/><small>internal/fixer/fixer.go:143</small>"]
    n56["Fixer.now<br/><small>internal/fixer/fixer.go:118</small>"]
    n59["Fixer.Handle<br/><small>internal/fixer/fixer.go:179</small>"]
  end
  subgraph g11["internal/console/console.go"]
    n32["Console.Blast<br/><small>internal/console/console.go:423</small>"]
    n33["Console.Timeline<br/><small>internal/console/console.go:117</small>"]
    n34["Console.Traffic<br/><small>internal/console/console.go:351</small>"]
    n68["BlastQueries<br/><small>internal/console/console.go:410</small>"]
    n69["ValidNamespace<br/><small>internal/console/console.go:79</small>"]
    n70["clean<br/><small>internal/console/console.go:112</small>"]
    n75["Console.journalEntries<br/><small>internal/console/console.go:235</small>"]
    n76["Console.now<br/><small>internal/console/console.go:68</small>"]
    n77["short<br/><small>internal/console/console.go:105</small>"]
    n78["TrafficQueries<br/><small>internal/console/console.go:329</small>"]
  end
  subgraph g12["internal/fix/fix.go"]
    n44["Proposal.Key<br/><small>internal/fix/fix.go:48</small>"]
  end
  subgraph g13["internal/services/history.go"]
    n50["Builder.History<br/><small>internal/services/history.go:63</small>"]
  end
  subgraph g14["internal/statusmap/statusmap.go"]
    n51["Builder.Build<br/><small>internal/statusmap/statusmap.go:177</small>"]
    n52["Map.Attach<br/><small>internal/statusmap/statusmap.go:483</small>"]
  end
  subgraph g15["internal/services/services.go"]
    n53["Builder.Build<br/><small>internal/services/services.go:160</small>"]
  end
  subgraph g16["internal/demo/github.go"]
    n54["GitHub.PR<br/><small>internal/demo/github.go:78</small>"]
  end
  subgraph g17["internal/gh/gh.go"]
    n57["Client.PR<br/><small>internal/gh/gh.go:228</small>"]
  end
  subgraph g18["internal/investigate/digest.go"]
    n60["Bundle.Digest<br/><small>internal/investigate/digest.go:17</small>"]
  end
  subgraph g19["internal/investigate/investigate.go"]
    n61["Investigator.Run<br/><small>internal/investigate/investigate.go:143</small>"]
  end
  subgraph g20["internal/demo/demo.go"]
    n71["Source.GetJSON<br/><small>internal/demo/demo.go:83</small>"]
    n72["Source.Query<br/><small>internal/demo/demo.go:375</small>"]
    n79["Source.QueryRange<br/><small>internal/demo/demo.go:454</small>"]
  end
  subgraph g21["internal/vm/vm.go"]
    n74["Client.Query<br/><small>internal/vm/vm.go:31</small>"]
  end
  n0 --> n1
  n0 --> n2
  n0 -.->|?| n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
  n0 -.->|registers| n7
  n0 --> n8
  n0 --> n9
  n0 --> n10
  n0 --> n11
  n0 --> n12
  n1 --> n13
  n5 --> n14
  n5 --> n15
  n8 -.->|?| n16
  n8 --> n17
  n8 --> n18
  n8 --> n19
  n8 --> n20
  n8 --> n21
  n8 --> n22
  n8 --> n23
  n8 --> n24
  n8 --> n25
  n8 --> n26
  n9 -.->|?| n27
  n9 --> n28
  n9 --> n29
  n9 --> n30
  n12 --> n11
  n14 --> n15
  n17 --> n31
  n19 --> n31
  n20 --> n32
  n20 --> n33
  n20 --> n34
  n20 --> n35
  n20 --> n17
  n20 -.->|registers| n36
  n20 -.->|registers| n37
  n20 --> n38
  n20 --> n39
  n20 --> n40
  n20 --> n41
  n20 --> n42
  n20 --> n25
  n20 --> n26
  n21 --> n35
  n21 --> n42
  n22 -.->|??| n43
  n22 -.->|??| n44
  n22 --> n3
  n22 --> n45
  n22 --> n46
  n22 --> n47
  n22 --> n42
  n22 --> n48
  n22 --> n49
  n23 --> n50
  n24 --> n16
  n24 --> n19
  n24 --> n51
  n24 -.->|?| n52
  n25 --> n53
  n27 -.->|??| n54
  n27 --> n55
  n27 --> n56
  n27 -.->|??| n57
  n27 -.->|?| n3
  n28 --> n16
  n28 --> n58
  n28 -.->|?| n59
  n28 -.->|?| n60
  n28 -.->|?| n61
  n28 --> n3
  n28 --> n62
  n28 --> n63
  n28 --> n42
  n28 --> n64
  n28 --> n65
  n29 --> n46
  n29 --> n42
  n29 --> n66
  n29 --> n67
  n32 --> n68
  n32 --> n69
  n32 --> n70
  n32 -.->|??| n71
  n32 -.->|??| n72
  n32 -.->|??| n73
  n32 -.->|??| n74
  n33 --> n75
  n33 --> n76
  n33 --> n69
  n33 --> n70
  n33 --> n77
  n33 -.->|??| n71
  n33 -.->|??| n73
  n34 --> n76
  n34 --> n78
  n34 --> n69
  n34 --> n70
  n34 -.->|??| n79
  n36 --> n3
  n36 --> n17
  n36 --> n26
  n37 -.->|?| n61
  n37 --> n3
  n37 --> n46
  n37 --> n47
  n37 --> n42
  n37 --> n49
  n37 --> n26
  n38 --> n16
  n38 --> n19
  n41 --> n19
  n43 --> n16
  n43 --> n58
  n48 --> n43
  n48 --> n16
  n48 --> n58
  n48 --> n3
  n50 -.->|??| n79
  n51 -.->|??| n58
  n51 -.->|??| n71
  n51 -.->|??| n72
  n51 -.->|??| n73
  n51 -.->|??| n74
  n53 -.->|??| n71
  n53 -.->|??| n72
  n53 -.->|??| n73
  n53 -.->|??| n74
  n55 --> n56
  n59 --> n56
  n59 -.->|?| n3
  n60 -.->|?| n16
  n61 --> n58
  n62 --> n69
  n62 --> n7
  n63 --> n16
  n63 --> n3
  n63 --> n42
  n63 --> n64
  n63 --> n65
  n63 --> n51
  n64 --> n3
  n64 --> n46
  n64 --> n7
  n64 --> n47
  n64 --> n42
  n65 --> n16
  n66 --> n3
  n75 --> n70
  n75 -.->|?| n19
  t0["+1 more"]:::faint
  n34 -.- t0
  t1["+2 more"]:::faint
  n36 -.- t1
  t2["+2 more"]:::faint
  n37 -.- t2
  t3["+2 more"]:::faint
  n40 -.- t3
  t4["+3 more"]:::faint
  n50 -.- t4
  t5["+9 more"]:::faint
  n51 -.- t5
  t6["+9 more"]:::faint
  n53 -.- t6
  t7["+2 more"]:::faint
  n57 -.- t7
  t8["+3 more"]:::faint
  n59 -.- t8
  t9["+6 more"]:::faint
  n60 -.- t9
  t10["+17 more"]:::faint
  n61 -.- t10
  t11["+1 more"]:::faint
  n62 -.- t11
  t12["+3 more"]:::faint
  n63 -.- t12
  t13["+1 more"]:::faint
  n64 -.- t13
  t14["+2 more"]:::faint
  n66 -.- t14
  t15["+2 more"]:::faint
  n70 -.- t15
  t16["+1 more"]:::faint
  n71 -.- t16
  t17["+4 more"]:::faint
  n72 -.- t17
  t18["+1 more"]:::faint
  n73 -.- t18
  t19["+2 more"]:::faint
  n75 -.- t19
  t20["+3 more"]:::faint
  n79 -.- t20
  classDef faint fill:#eee,stroke:#bbb,color:#777
```
