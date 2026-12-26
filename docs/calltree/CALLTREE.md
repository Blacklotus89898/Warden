# Call tree

Edges: solid = resolved, `?` = guessed by name, `??` = ambiguous, grey = unresolved or library.

| Entry point | Functions | Cut off |
|---|---:|---:|
| [`cmd/warden-demo/main.go::main`](#cmdwarden-demomaingomain) | 80 | 70 |
| [`cmd/warden-fixcheck/main.go::main`](#cmdwarden-fixcheckmaingomain) | 19 | 0 |
| [`main.go::main`](#maingomain) | 80 | 77 |

## `cmd/warden-demo/main.go::main`

80 functions, 159 calls, 70 cut off by limits

```mermaid
flowchart LR
  subgraph g0["cmd/warden-demo/main.go"]
    n0["main<br/><small>cmd/warden-demo/main.go:41</small>"]
    n1["fail<br/><small>cmd/warden-demo/main.go:155</small>"]
    n2["seed<br/><small>cmd/warden-demo/main.go:100</small>"]
  end
  subgraph g1["internal/demo/demo.go"]
    n3["Credentials<br/><small>internal/demo/demo.go:572</small>"]
    n4["New<br/><small>internal/demo/demo.go:69</small>"]
    n65["Source.GetJSON<br/><small>internal/demo/demo.go:86</small>"]
    n66["Source.Query<br/><small>internal/demo/demo.go:382</small>"]
    n73["Source.QueryRange<br/><small>internal/demo/demo.go:467</small>"]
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
    n7["Server.Routes<br/><small>internal/server/server.go:403</small>"]
    n8["Server.Start<br/><small>internal/server/server.go:159</small>"]
    n15["Server.Accept<br/><small>internal/server/server.go:218</small>"]
    n16["Server.historyJSON<br/><small>internal/server/server.go:621</small>"]
    n17["Server.mapJSON<br/><small>internal/server/server.go:559</small>"]
    n18["Server.servicesJSON<br/><small>internal/server/server.go:594</small>"]
    n19["writeJSON<br/><small>internal/server/server.go:648</small>"]
    n21["Server.investigate<br/><small>internal/server/server.go:253</small>"]
    n35["Server.now<br/><small>internal/server/server.go:204</small>"]
    n41["Server.cap<br/><small>internal/server/server.go:197</small>"]
    n42["Server.skip<br/><small>internal/server/server.go:211</small>"]
    n43["newID<br/><small>internal/server/server.go:191</small>"]
    n56["Server.digestActions<br/><small>internal/server/server.go:385</small>"]
    n57["Server.hold<br/><small>internal/server/server.go:289</small>"]
    n58["Server.send<br/><small>internal/server/server.go:349</small>"]
    n59["groupKey<br/><small>internal/server/server.go:280</small>"]
  end
  subgraph g5["internal/alert/alert.go"]
    n9["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n36["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n52["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g6["internal/server/console.go"]
    n13["Server.consoleRoutes<br/><small>internal/server/console.go:46</small>"]
    n14["Server.credMetrics<br/><small>internal/server/console.go:431</small>"]
    n29["Server.handleDiagnosis<br/><small>internal/server/console.go:384</small>"]
    n30["Server.handleInvestigate<br/><small>internal/server/console.go:315</small>"]
    n31["Server.investigationRows<br/><small>internal/server/console.go:277</small>"]
    n32["Server.signInRequired<br/><small>internal/server/console.go:233</small>"]
    n33["Server.user<br/><small>internal/server/console.go:208</small>"]
    n34["Server.withFixOutcomes<br/><small>internal/server/console.go:452</small>"]
    n76["Server.writeGuard<br/><small>internal/server/console.go:247</small>"]
    n77["validName<br/><small>internal/server/console.go:416</small>"]
    n79["trimUser<br/><small>internal/server/console.go:237</small>"]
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
    n25["Console.Blast<br/><small>internal/console/console.go:431</small>"]
    n26["Console.Timeline<br/><small>internal/console/console.go:121</small>"]
    n27["Console.Traffic<br/><small>internal/console/console.go:359</small>"]
    n62["BlastQueries<br/><small>internal/console/console.go:418</small>"]
    n63["ValidNamespace<br/><small>internal/console/console.go:83</small>"]
    n64["clean<br/><small>internal/console/console.go:116</small>"]
    n69["Console.journalEntries<br/><small>internal/console/console.go:241</small>"]
    n70["Console.now<br/><small>internal/console/console.go:72</small>"]
    n71["short<br/><small>internal/console/console.go:109</small>"]
    n72["TrafficQueries<br/><small>internal/console/console.go:337</small>"]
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
    n45["Builder.Build<br/><small>internal/statusmap/statusmap.go:219</small>"]
    n46["Map.Attach<br/><small>internal/statusmap/statusmap.go:526</small>"]
  end
  subgraph g14["internal/services/services.go"]
    n47["Builder.Build<br/><small>internal/services/services.go:174</small>"]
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
    n55["Investigator.Run<br/><small>internal/investigate/investigate.go:145</small>"]
  end
  subgraph g19["internal/kube/kube.go"]
    n67["Client.GetJSON<br/><small>internal/kube/kube.go:130</small>"]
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
  t1["+10 more"]:::faint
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

80 functions, 154 calls, 77 cut off by limits

```mermaid
flowchart LR
  subgraph g0["main.go"]
    n0["main<br/><small>main.go:44</small>"]
    n11["authFromEnv<br/><small>main.go:242</small>"]
    n12["envOr<br/><small>main.go:205</small>"]
    n13["fixerFromEnv<br/><small>main.go:215</small>"]
    n14["linkURL<br/><small>main.go:197</small>"]
  end
  subgraph g1["internal/creds/creds.go"]
    n1["Load<br/><small>internal/creds/creds.go:49</small>"]
    n15["Parse<br/><small>internal/creds/creds.go:58</small>"]
    n37["Schedule<br/><small>internal/creds/creds.go:90</small>"]
  end
  subgraph g2["internal/fix/quantity.go"]
    n2["ParseMi<br/><small>internal/fix/quantity.go:22</small>"]
  end
  subgraph g3["internal/journal/journal.go"]
    n3["Journal.Append<br/><small>internal/journal/journal.go:74</small>"]
    n4["Open<br/><small>internal/journal/journal.go:55</small>"]
    n19["Journal.ByRef<br/><small>internal/journal/journal.go:116</small>"]
    n20["Journal.Counts<br/><small>internal/journal/journal.go:129</small>"]
    n21["Journal.List<br/><small>internal/journal/journal.go:101</small>"]
    n33["Journal.query<br/><small>internal/journal/journal.go:147</small>"]
    n47["Journal.Claim<br/><small>internal/journal/journal.go:92</small>"]
    n48["Journal.CountSince<br/><small>internal/journal/journal.go:121</small>"]
  end
  subgraph g4["internal/journal/snapshot.go"]
    n5["SnapshotFile<br/><small>internal/journal/snapshot.go:19</small>"]
    n16["checkCopy<br/><small>internal/journal/snapshot.go:59</small>"]
    n17["readOnlyURI<br/><small>internal/journal/snapshot.go:49</small>"]
  end
  subgraph g5["internal/kube/kube.go"]
    n6["InCluster<br/><small>internal/kube/kube.go:65</small>"]
    n75["Client.GetJSON<br/><small>internal/kube/kube.go:130</small>"]
  end
  subgraph g6["internal/server/server.go"]
    n7["Server.InvestigationURL<br/><small>internal/server/server.go:368</small>"]
    n8["Server.Routes<br/><small>internal/server/server.go:403</small>"]
    n9["Server.Start<br/><small>internal/server/server.go:159</small>"]
    n24["Server.Accept<br/><small>internal/server/server.go:218</small>"]
    n25["Server.historyJSON<br/><small>internal/server/server.go:621</small>"]
    n26["Server.mapJSON<br/><small>internal/server/server.go:559</small>"]
    n27["Server.servicesJSON<br/><small>internal/server/server.go:594</small>"]
    n28["writeJSON<br/><small>internal/server/server.go:648</small>"]
    n30["Server.investigate<br/><small>internal/server/server.go:253</small>"]
    n44["Server.now<br/><small>internal/server/server.go:204</small>"]
    n49["Server.cap<br/><small>internal/server/server.go:197</small>"]
    n50["Server.skip<br/><small>internal/server/server.go:211</small>"]
    n51["newID<br/><small>internal/server/server.go:191</small>"]
    n64["Server.digestActions<br/><small>internal/server/server.go:385</small>"]
    n65["Server.hold<br/><small>internal/server/server.go:289</small>"]
    n66["Server.send<br/><small>internal/server/server.go:349</small>"]
    n67["groupKey<br/><small>internal/server/server.go:280</small>"]
  end
  subgraph g7["internal/server/summary.go"]
    n10["ParseSummaryAt<br/><small>internal/server/summary.go:35</small>"]
    n31["Server.summaryLoop<br/><small>internal/server/summary.go:66</small>"]
    n32["Summary.enabled<br/><small>internal/server/summary.go:32</small>"]
    n68["Server.SendSummary<br/><small>internal/server/summary.go:83</small>"]
    n69["Summary.next<br/><small>internal/server/summary.go:57</small>"]
  end
  subgraph g8["internal/alert/alert.go"]
    n18["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n45["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n60["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g9["internal/server/console.go"]
    n22["Server.consoleRoutes<br/><small>internal/server/console.go:46</small>"]
    n23["Server.credMetrics<br/><small>internal/server/console.go:431</small>"]
    n38["Server.handleDiagnosis<br/><small>internal/server/console.go:384</small>"]
    n39["Server.handleInvestigate<br/><small>internal/server/console.go:315</small>"]
    n40["Server.investigationRows<br/><small>internal/server/console.go:277</small>"]
    n41["Server.signInRequired<br/><small>internal/server/console.go:233</small>"]
    n42["Server.user<br/><small>internal/server/console.go:208</small>"]
    n43["Server.withFixOutcomes<br/><small>internal/server/console.go:452</small>"]
  end
  subgraph g10["internal/fixer/fixer.go"]
    n29["Fixer.Poll<br/><small>internal/fixer/fixer.go:440</small>"]
    n57["Fixer.load<br/><small>internal/fixer/fixer.go:143</small>"]
    n58["Fixer.now<br/><small>internal/fixer/fixer.go:118</small>"]
    n61["Fixer.Handle<br/><small>internal/fixer/fixer.go:179</small>"]
  end
  subgraph g11["internal/console/console.go"]
    n34["Console.Blast<br/><small>internal/console/console.go:431</small>"]
    n35["Console.Timeline<br/><small>internal/console/console.go:121</small>"]
    n36["Console.Traffic<br/><small>internal/console/console.go:359</small>"]
    n70["BlastQueries<br/><small>internal/console/console.go:418</small>"]
    n71["ValidNamespace<br/><small>internal/console/console.go:83</small>"]
    n72["clean<br/><small>internal/console/console.go:116</small>"]
    n77["Console.journalEntries<br/><small>internal/console/console.go:241</small>"]
    n78["Console.now<br/><small>internal/console/console.go:72</small>"]
    n79["short<br/><small>internal/console/console.go:109</small>"]
  end
  subgraph g12["internal/fix/fix.go"]
    n46["Proposal.Key<br/><small>internal/fix/fix.go:48</small>"]
  end
  subgraph g13["internal/services/history.go"]
    n52["Builder.History<br/><small>internal/services/history.go:63</small>"]
  end
  subgraph g14["internal/statusmap/statusmap.go"]
    n53["Builder.Build<br/><small>internal/statusmap/statusmap.go:219</small>"]
    n54["Map.Attach<br/><small>internal/statusmap/statusmap.go:526</small>"]
  end
  subgraph g15["internal/services/services.go"]
    n55["Builder.Build<br/><small>internal/services/services.go:174</small>"]
  end
  subgraph g16["internal/demo/github.go"]
    n56["GitHub.PR<br/><small>internal/demo/github.go:78</small>"]
  end
  subgraph g17["internal/gh/gh.go"]
    n59["Client.PR<br/><small>internal/gh/gh.go:228</small>"]
  end
  subgraph g18["internal/investigate/digest.go"]
    n62["Bundle.Digest<br/><small>internal/investigate/digest.go:17</small>"]
  end
  subgraph g19["internal/investigate/investigate.go"]
    n63["Investigator.Run<br/><small>internal/investigate/investigate.go:145</small>"]
  end
  subgraph g20["internal/demo/demo.go"]
    n73["Source.GetJSON<br/><small>internal/demo/demo.go:86</small>"]
    n74["Source.Query<br/><small>internal/demo/demo.go:382</small>"]
  end
  subgraph g21["internal/vm/vm.go"]
    n76["Client.Query<br/><small>internal/vm/vm.go:31</small>"]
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
  n0 --> n13
  n0 --> n14
  n1 --> n15
  n5 --> n16
  n5 --> n17
  n8 -.->|?| n18
  n8 --> n19
  n8 --> n20
  n8 --> n21
  n8 --> n22
  n8 --> n23
  n8 --> n24
  n8 --> n25
  n8 --> n26
  n8 --> n27
  n8 --> n28
  n9 -.->|?| n29
  n9 --> n30
  n9 --> n31
  n9 --> n32
  n13 --> n12
  n16 --> n17
  n19 --> n33
  n21 --> n33
  n22 --> n34
  n22 --> n35
  n22 --> n36
  n22 --> n37
  n22 --> n19
  n22 -.->|registers| n38
  n22 -.->|registers| n39
  n22 --> n40
  n22 --> n41
  n22 --> n42
  n22 --> n43
  n22 --> n44
  n22 --> n27
  n22 --> n28
  n23 --> n37
  n23 --> n44
  n24 -.->|??| n45
  n24 -.->|??| n46
  n24 --> n3
  n24 --> n47
  n24 --> n48
  n24 --> n49
  n24 --> n44
  n24 --> n50
  n24 --> n51
  n25 --> n52
  n26 --> n18
  n26 --> n21
  n26 --> n53
  n26 -.->|?| n54
  n27 --> n55
  n29 -.->|??| n56
  n29 --> n57
  n29 --> n58
  n29 -.->|??| n59
  n29 -.->|?| n3
  n30 --> n18
  n30 --> n60
  n30 -.->|?| n61
  n30 -.->|?| n62
  n30 -.->|?| n63
  n30 --> n3
  n30 --> n64
  n30 --> n65
  n30 --> n44
  n30 --> n66
  n30 --> n67
  n31 --> n48
  n31 --> n44
  n31 --> n68
  n31 --> n69
  n34 --> n70
  n34 --> n71
  n34 --> n72
  n34 -.->|??| n73
  n34 -.->|??| n74
  n34 -.->|??| n75
  n34 -.->|??| n76
  n35 --> n77
  n35 --> n78
  n35 --> n71
  n35 --> n72
  n35 --> n79
  n35 -.->|??| n73
  n35 -.->|??| n75
  n36 --> n78
  n36 --> n71
  n36 --> n72
  n38 --> n3
  n38 --> n19
  n38 --> n28
  n39 -.->|?| n63
  n39 --> n3
  n39 --> n48
  n39 --> n49
  n39 --> n44
  n39 --> n51
  n39 --> n28
  n40 --> n18
  n40 --> n21
  n43 --> n21
  n45 --> n18
  n45 --> n60
  n50 --> n45
  n50 --> n18
  n50 --> n60
  n50 --> n3
  n53 -.->|??| n60
  n53 -.->|??| n73
  n53 -.->|??| n74
  n53 -.->|??| n75
  n53 -.->|??| n76
  n55 -.->|??| n73
  n55 -.->|??| n74
  n55 -.->|??| n75
  n55 -.->|??| n76
  n57 --> n58
  n61 --> n58
  n61 -.->|?| n3
  n62 -.->|?| n18
  n63 --> n60
  n64 --> n71
  n64 --> n7
  n65 --> n18
  n65 --> n3
  n65 --> n44
  n65 --> n66
  n65 --> n67
  n65 --> n53
  n66 --> n3
  n66 --> n48
  n66 --> n7
  n66 --> n49
  n66 --> n44
  n67 --> n18
  n68 --> n3
  n77 --> n72
  n77 -.->|?| n21
  t0["+3 more"]:::faint
  n36 -.- t0
  t1["+2 more"]:::faint
  n38 -.- t1
  t2["+2 more"]:::faint
  n39 -.- t2
  t3["+2 more"]:::faint
  n42 -.- t3
  t4["+4 more"]:::faint
  n52 -.- t4
  t5["+10 more"]:::faint
  n53 -.- t5
  t6["+9 more"]:::faint
  n55 -.- t6
  t7["+2 more"]:::faint
  n59 -.- t7
  t8["+3 more"]:::faint
  n61 -.- t8
  t9["+6 more"]:::faint
  n62 -.- t9
  t10["+17 more"]:::faint
  n63 -.- t10
  t11["+1 more"]:::faint
  n64 -.- t11
  t12["+3 more"]:::faint
  n65 -.- t12
  t13["+1 more"]:::faint
  n66 -.- t13
  t14["+2 more"]:::faint
  n68 -.- t14
  t15["+2 more"]:::faint
  n72 -.- t15
  t16["+1 more"]:::faint
  n73 -.- t16
  t17["+4 more"]:::faint
  n74 -.- t17
  t18["+1 more"]:::faint
  n75 -.- t18
  t19["+2 more"]:::faint
  n77 -.- t19
  classDef faint fill:#eee,stroke:#bbb,color:#777
```
