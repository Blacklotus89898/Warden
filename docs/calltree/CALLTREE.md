# Call tree

Edges: solid = resolved, `?` = guessed by name, `??` = ambiguous, grey = unresolved or library.

| Entry point | Functions | Cut off |
|---|---:|---:|
| [`cmd/warden-demo/main.go::main`](#cmdwarden-demomaingomain) | 80 | 85 |
| [`cmd/warden-fixcheck/main.go::main`](#cmdwarden-fixcheckmaingomain) | 19 | 0 |
| [`main.go::main`](#maingomain) | 80 | 102 |

## `cmd/warden-demo/main.go::main`

80 functions, 153 calls, 85 cut off by limits

```mermaid
flowchart LR
  subgraph g0["cmd/warden-demo/main.go"]
    n0["main<br/><small>cmd/warden-demo/main.go:42</small>"]
    n1["fail<br/><small>cmd/warden-demo/main.go:157</small>"]
    n2["seed<br/><small>cmd/warden-demo/main.go:102</small>"]
  end
  subgraph g1["internal/demo/demo.go"]
    n3["Credentials<br/><small>internal/demo/demo.go:572</small>"]
    n4["New<br/><small>internal/demo/demo.go:69</small>"]
    n70["Source.GetJSON<br/><small>internal/demo/demo.go:86</small>"]
    n71["Source.Query<br/><small>internal/demo/demo.go:382</small>"]
    n78["Source.QueryRange<br/><small>internal/demo/demo.go:467</small>"]
  end
  subgraph g2["internal/demo/kb.go"]
    n5["WriteKB<br/><small>internal/demo/kb.go:18</small>"]
  end
  subgraph g3["internal/journal/journal.go"]
    n6["Open<br/><small>internal/journal/journal.go:72</small>"]
    n10["Journal.ByRef<br/><small>internal/journal/journal.go:133</small>"]
    n11["Journal.Counts<br/><small>internal/journal/journal.go:146</small>"]
    n12["Journal.List<br/><small>internal/journal/journal.go:118</small>"]
    n27["Journal.query<br/><small>internal/journal/journal.go:166</small>"]
    n42["Journal.Append<br/><small>internal/journal/journal.go:91</small>"]
    n43["Journal.Claim<br/><small>internal/journal/journal.go:109</small>"]
    n44["Journal.CountSince<br/><small>internal/journal/journal.go:138</small>"]
  end
  subgraph g4["internal/server/server.go"]
    n7["Server.Routes<br/><small>internal/server/server.go:419</small>"]
    n8["Server.Start<br/><small>internal/server/server.go:175</small>"]
    n15["Server.Accept<br/><small>internal/server/server.go:234</small>"]
    n16["Server.historyJSON<br/><small>internal/server/server.go:638</small>"]
    n17["Server.mapJSON<br/><small>internal/server/server.go:576</small>"]
    n18["Server.servicesJSON<br/><small>internal/server/server.go:611</small>"]
    n19["writeJSON<br/><small>internal/server/server.go:665</small>"]
    n24["Server.investigate<br/><small>internal/server/server.go:269</small>"]
    n38["Server.now<br/><small>internal/server/server.go:220</small>"]
    n45["Server.cap<br/><small>internal/server/server.go:213</small>"]
    n46["Server.skip<br/><small>internal/server/server.go:227</small>"]
    n47["newID<br/><small>internal/server/server.go:207</small>"]
    n61["Server.digestActions<br/><small>internal/server/server.go:401</small>"]
    n62["Server.hold<br/><small>internal/server/server.go:305</small>"]
    n63["Server.send<br/><small>internal/server/server.go:365</small>"]
    n64["groupKey<br/><small>internal/server/server.go:296</small>"]
  end
  subgraph g5["internal/alert/alert.go"]
    n9["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n40["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n57["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g6["internal/server/console.go"]
    n13["Server.consoleRoutes<br/><small>internal/server/console.go:46</small>"]
    n14["Server.credMetrics<br/><small>internal/server/console.go:451</small>"]
    n32["Server.handleDiagnosis<br/><small>internal/server/console.go:404</small>"]
    n33["Server.handleInvestigate<br/><small>internal/server/console.go:335</small>"]
    n34["Server.investigationRows<br/><small>internal/server/console.go:297</small>"]
    n35["Server.signInRequired<br/><small>internal/server/console.go:253</small>"]
    n36["Server.user<br/><small>internal/server/console.go:228</small>"]
    n37["Server.withFixOutcomes<br/><small>internal/server/console.go:472</small>"]
  end
  subgraph g7["internal/server/token.go"]
    n20["Server.alertRejected<br/><small>internal/server/token.go:52</small>"]
    n21["Server.needToken<br/><small>internal/server/token.go:36</small>"]
    n22["Server.tokenMetrics<br/><small>internal/server/token.go:58</small>"]
    n52["Server.tokenOK<br/><small>internal/server/token.go:15</small>"]
  end
  subgraph g8["internal/fixer/fixer.go"]
    n23["Fixer.Poll<br/><small>internal/fixer/fixer.go:440</small>"]
    n54["Fixer.load<br/><small>internal/fixer/fixer.go:143</small>"]
    n55["Fixer.now<br/><small>internal/fixer/fixer.go:118</small>"]
    n58["Fixer.Handle<br/><small>internal/fixer/fixer.go:179</small>"]
  end
  subgraph g9["internal/server/summary.go"]
    n25["Server.summaryLoop<br/><small>internal/server/summary.go:66</small>"]
    n26["Summary.enabled<br/><small>internal/server/summary.go:32</small>"]
    n65["Server.SendSummary<br/><small>internal/server/summary.go:83</small>"]
    n66["Summary.next<br/><small>internal/server/summary.go:57</small>"]
  end
  subgraph g10["internal/console/console.go"]
    n28["Console.Blast<br/><small>internal/console/console.go:431</small>"]
    n29["Console.Timeline<br/><small>internal/console/console.go:121</small>"]
    n30["Console.Traffic<br/><small>internal/console/console.go:359</small>"]
    n67["BlastQueries<br/><small>internal/console/console.go:418</small>"]
    n68["ValidNamespace<br/><small>internal/console/console.go:83</small>"]
    n69["clean<br/><small>internal/console/console.go:116</small>"]
    n74["Console.journalEntries<br/><small>internal/console/console.go:241</small>"]
    n75["Console.now<br/><small>internal/console/console.go:72</small>"]
    n76["short<br/><small>internal/console/console.go:109</small>"]
    n77["TrafficQueries<br/><small>internal/console/console.go:337</small>"]
  end
  subgraph g11["internal/creds/creds.go"]
    n31["Schedule<br/><small>internal/creds/creds.go:90</small>"]
  end
  subgraph g12["internal/server/setup.go"]
    n39["Server.setupRoutes<br/><small>internal/server/setup.go:40</small>"]
  end
  subgraph g13["internal/fix/fix.go"]
    n41["Proposal.Key<br/><small>internal/fix/fix.go:48</small>"]
  end
  subgraph g14["internal/services/history.go"]
    n48["Builder.History<br/><small>internal/services/history.go:63</small>"]
  end
  subgraph g15["internal/statusmap/statusmap.go"]
    n49["Builder.Build<br/><small>internal/statusmap/statusmap.go:219</small>"]
    n50["Map.Attach<br/><small>internal/statusmap/statusmap.go:526</small>"]
  end
  subgraph g16["internal/services/services.go"]
    n51["Builder.Build<br/><small>internal/services/services.go:174</small>"]
  end
  subgraph g17["internal/demo/github.go"]
    n53["GitHub.PR<br/><small>internal/demo/github.go:78</small>"]
  end
  subgraph g18["internal/gh/gh.go"]
    n56["Client.PR<br/><small>internal/gh/gh.go:228</small>"]
  end
  subgraph g19["internal/investigate/digest.go"]
    n59["Bundle.Digest<br/><small>internal/investigate/digest.go:17</small>"]
  end
  subgraph g20["internal/investigate/investigate.go"]
    n60["Investigator.Run<br/><small>internal/investigate/investigate.go:149</small>"]
  end
  subgraph g21["internal/kube/kube.go"]
    n72["Client.GetJSON<br/><small>internal/kube/kube.go:130</small>"]
  end
  subgraph g22["internal/vm/vm.go"]
    n73["Client.Query<br/><small>internal/vm/vm.go:31</small>"]
    n79["Client.QueryRange<br/><small>internal/vm/vm.go:82</small>"]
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
  n7 -.->|registers| n20
  n7 --> n21
  n7 --> n22
  n8 -.->|?| n23
  n8 --> n24
  n8 --> n25
  n8 --> n26
  n10 --> n27
  n12 --> n27
  n13 --> n28
  n13 --> n29
  n13 --> n30
  n13 --> n31
  n13 --> n10
  n13 -.->|registers| n32
  n13 -.->|registers| n33
  n13 --> n34
  n13 --> n35
  n13 --> n36
  n13 --> n37
  n13 --> n38
  n13 --> n18
  n13 --> n19
  n13 --> n39
  n14 --> n31
  n14 --> n38
  n15 -.->|??| n40
  n15 -.->|??| n41
  n15 --> n42
  n15 --> n43
  n15 --> n44
  n15 --> n45
  n15 --> n38
  n15 --> n46
  n15 --> n47
  n16 --> n48
  n17 --> n9
  n17 --> n12
  n17 --> n49
  n17 -.->|?| n50
  n18 --> n51
  n21 --> n52
  n23 -.->|??| n53
  n23 --> n54
  n23 --> n55
  n23 -.->|??| n56
  n23 -.->|?| n42
  n24 --> n9
  n24 --> n57
  n24 -.->|?| n58
  n24 -.->|?| n59
  n24 -.->|?| n60
  n24 --> n42
  n24 --> n61
  n24 --> n62
  n24 --> n38
  n24 --> n63
  n24 --> n64
  n25 --> n44
  n25 --> n38
  n25 --> n65
  n25 --> n66
  n28 --> n67
  n28 --> n68
  n28 --> n69
  n28 -.->|??| n70
  n28 -.->|??| n71
  n28 -.->|??| n72
  n28 -.->|??| n73
  n29 --> n74
  n29 --> n75
  n29 --> n68
  n29 --> n69
  n29 --> n76
  n29 -.->|??| n70
  n29 -.->|??| n72
  n30 --> n75
  n30 --> n77
  n30 --> n68
  n30 --> n69
  n30 -.->|??| n78
  n30 -.->|??| n79
  n32 --> n42
  n32 --> n10
  n32 --> n19
  n33 -.->|?| n60
  n33 --> n42
  n33 --> n44
  n33 --> n45
  n33 --> n38
  n33 --> n47
  n33 --> n19
  n34 --> n9
  n34 --> n12
  n37 --> n12
  n39 --> n38
  n39 --> n19
  n40 --> n9
  n40 --> n57
  n46 --> n40
  n46 --> n9
  n46 --> n57
  n46 --> n42
  n48 -.->|??| n78
  n48 -.->|??| n79
  n49 -.->|??| n57
  n49 -.->|??| n70
  n49 -.->|??| n71
  n49 -.->|??| n72
  n49 -.->|??| n73
  n51 -.->|??| n70
  n51 -.->|??| n71
  n51 -.->|??| n72
  n51 -.->|??| n73
  n54 --> n55
  n58 --> n55
  n58 -.->|?| n42
  n59 -.->|?| n9
  n60 --> n57
  n61 --> n68
  n62 --> n9
  n62 --> n42
  n62 --> n38
  n62 --> n63
  n62 --> n64
  n62 --> n49
  n63 --> n42
  n63 --> n44
  n63 --> n45
  n63 --> n38
  n64 --> n9
  n65 --> n42
  n74 --> n69
  n74 -.->|?| n12
  t0["+2 more"]:::faint
  n32 -.- t0
  t1["+2 more"]:::faint
  n33 -.- t1
  t2["+3 more"]:::faint
  n36 -.- t2
  t3["+3 more"]:::faint
  n39 -.- t3
  t4["+2 more"]:::faint
  n48 -.- t4
  t5["+10 more"]:::faint
  n49 -.- t5
  t6["+9 more"]:::faint
  n51 -.- t6
  t7["+2 more"]:::faint
  n56 -.- t7
  t8["+3 more"]:::faint
  n58 -.- t8
  t9["+6 more"]:::faint
  n59 -.- t9
  t10["+17 more"]:::faint
  n60 -.- t10
  t11["+2 more"]:::faint
  n61 -.- t11
  t12["+3 more"]:::faint
  n62 -.- t12
  t13["+4 more"]:::faint
  n63 -.- t13
  t14["+4 more"]:::faint
  n65 -.- t14
  t15["+2 more"]:::faint
  n69 -.- t15
  t16["+1 more"]:::faint
  n70 -.- t16
  t17["+4 more"]:::faint
  n71 -.- t17
  t18["+1 more"]:::faint
  n72 -.- t18
  t19["+2 more"]:::faint
  n74 -.- t19
  t20["+3 more"]:::faint
  n78 -.- t20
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

80 functions, 141 calls, 102 cut off by limits

```mermaid
flowchart LR
  subgraph g0["main.go"]
    n0["main<br/><small>main.go:45</small>"]
    n15["apiTokenFromEnv<br/><small>main.go:294</small>"]
    n16["authFromEnv<br/><small>main.go:316</small>"]
    n17["envOr<br/><small>main.go:257</small>"]
    n18["fixerFromEnv<br/><small>main.go:267</small>"]
    n19["linkURL<br/><small>main.go:249</small>"]
  end
  subgraph g1["internal/creds/creds.go"]
    n1["Load<br/><small>internal/creds/creds.go:49</small>"]
    n20["Parse<br/><small>internal/creds/creds.go:58</small>"]
    n46["Schedule<br/><small>internal/creds/creds.go:90</small>"]
  end
  subgraph g2["internal/fix/quantity.go"]
    n2["ParseMi<br/><small>internal/fix/quantity.go:22</small>"]
  end
  subgraph g3["internal/journal/journal.go"]
    n3["Journal.Append<br/><small>internal/journal/journal.go:91</small>"]
    n4["Open<br/><small>internal/journal/journal.go:72</small>"]
    n25["Journal.ByRef<br/><small>internal/journal/journal.go:133</small>"]
    n26["Journal.Counts<br/><small>internal/journal/journal.go:146</small>"]
    n27["Journal.List<br/><small>internal/journal/journal.go:118</small>"]
    n42["Journal.query<br/><small>internal/journal/journal.go:166</small>"]
    n57["Journal.Claim<br/><small>internal/journal/journal.go:109</small>"]
    n58["Journal.CountSince<br/><small>internal/journal/journal.go:138</small>"]
  end
  subgraph g4["internal/journal/retention.go"]
    n5["RetentionDays<br/><small>internal/journal/retention.go:66</small>"]
    n6["RunRetention<br/><small>internal/journal/retention.go:80</small>"]
    n21["Journal.Prune<br/><small>internal/journal/retention.go:30</small>"]
  end
  subgraph g5["internal/journal/rotate.go"]
    n7["SnapshotRotate<br/><small>internal/journal/rotate.go:28</small>"]
  end
  subgraph g6["internal/journal/snapshot.go"]
    n8["SnapshotFile<br/><small>internal/journal/snapshot.go:19</small>"]
    n23["checkCopy<br/><small>internal/journal/snapshot.go:59</small>"]
    n24["readOnlyURI<br/><small>internal/journal/snapshot.go:49</small>"]
  end
  subgraph g7["internal/kube/kube.go"]
    n9["InCluster<br/><small>internal/kube/kube.go:65</small>"]
  end
  subgraph g8["internal/notify/webhook.go"]
    n10["ParseFormat<br/><small>internal/notify/webhook.go:23</small>"]
  end
  subgraph g9["internal/server/server.go"]
    n11["Server.InvestigationURL<br/><small>internal/server/server.go:384</small>"]
    n12["Server.Routes<br/><small>internal/server/server.go:419</small>"]
    n13["Server.Start<br/><small>internal/server/server.go:175</small>"]
    n30["Server.Accept<br/><small>internal/server/server.go:234</small>"]
    n31["Server.historyJSON<br/><small>internal/server/server.go:638</small>"]
    n32["Server.mapJSON<br/><small>internal/server/server.go:576</small>"]
    n33["Server.servicesJSON<br/><small>internal/server/server.go:611</small>"]
    n34["writeJSON<br/><small>internal/server/server.go:665</small>"]
    n39["Server.investigate<br/><small>internal/server/server.go:269</small>"]
    n53["Server.now<br/><small>internal/server/server.go:220</small>"]
    n59["Server.cap<br/><small>internal/server/server.go:213</small>"]
    n60["Server.skip<br/><small>internal/server/server.go:227</small>"]
    n61["newID<br/><small>internal/server/server.go:207</small>"]
    n75["Server.digestActions<br/><small>internal/server/server.go:401</small>"]
    n76["Server.hold<br/><small>internal/server/server.go:305</small>"]
    n77["Server.send<br/><small>internal/server/server.go:365</small>"]
    n78["groupKey<br/><small>internal/server/server.go:296</small>"]
  end
  subgraph g10["internal/server/summary.go"]
    n14["ParseSummaryAt<br/><small>internal/server/summary.go:35</small>"]
    n40["Server.summaryLoop<br/><small>internal/server/summary.go:66</small>"]
    n41["Summary.enabled<br/><small>internal/server/summary.go:32</small>"]
    n79["Server.SendSummary<br/><small>internal/server/summary.go:83</small>"]
  end
  subgraph g11["internal/alert/alert.go"]
    n22["Alert.Name<br/><small>internal/alert/alert.go:44</small>"]
    n55["Alert.Key<br/><small>internal/alert/alert.go:35</small>"]
    n71["Alert.Namespace<br/><small>internal/alert/alert.go:47</small>"]
  end
  subgraph g12["internal/server/console.go"]
    n28["Server.consoleRoutes<br/><small>internal/server/console.go:46</small>"]
    n29["Server.credMetrics<br/><small>internal/server/console.go:451</small>"]
    n47["Server.handleDiagnosis<br/><small>internal/server/console.go:404</small>"]
    n48["Server.handleInvestigate<br/><small>internal/server/console.go:335</small>"]
    n49["Server.investigationRows<br/><small>internal/server/console.go:297</small>"]
    n50["Server.signInRequired<br/><small>internal/server/console.go:253</small>"]
    n51["Server.user<br/><small>internal/server/console.go:228</small>"]
    n52["Server.withFixOutcomes<br/><small>internal/server/console.go:472</small>"]
  end
  subgraph g13["internal/server/token.go"]
    n35["Server.alertRejected<br/><small>internal/server/token.go:52</small>"]
    n36["Server.needToken<br/><small>internal/server/token.go:36</small>"]
    n37["Server.tokenMetrics<br/><small>internal/server/token.go:58</small>"]
    n66["Server.tokenOK<br/><small>internal/server/token.go:15</small>"]
  end
  subgraph g14["internal/fixer/fixer.go"]
    n38["Fixer.Poll<br/><small>internal/fixer/fixer.go:440</small>"]
    n68["Fixer.load<br/><small>internal/fixer/fixer.go:143</small>"]
    n69["Fixer.now<br/><small>internal/fixer/fixer.go:118</small>"]
    n72["Fixer.Handle<br/><small>internal/fixer/fixer.go:179</small>"]
  end
  subgraph g15["internal/console/console.go"]
    n43["Console.Blast<br/><small>internal/console/console.go:431</small>"]
    n44["Console.Timeline<br/><small>internal/console/console.go:121</small>"]
    n45["Console.Traffic<br/><small>internal/console/console.go:359</small>"]
  end
  subgraph g16["internal/server/setup.go"]
    n54["Server.setupRoutes<br/><small>internal/server/setup.go:40</small>"]
  end
  subgraph g17["internal/fix/fix.go"]
    n56["Proposal.Key<br/><small>internal/fix/fix.go:48</small>"]
  end
  subgraph g18["internal/services/history.go"]
    n62["Builder.History<br/><small>internal/services/history.go:63</small>"]
  end
  subgraph g19["internal/statusmap/statusmap.go"]
    n63["Builder.Build<br/><small>internal/statusmap/statusmap.go:219</small>"]
    n64["Map.Attach<br/><small>internal/statusmap/statusmap.go:526</small>"]
  end
  subgraph g20["internal/services/services.go"]
    n65["Builder.Build<br/><small>internal/services/services.go:174</small>"]
  end
  subgraph g21["internal/demo/github.go"]
    n67["GitHub.PR<br/><small>internal/demo/github.go:78</small>"]
  end
  subgraph g22["internal/gh/gh.go"]
    n70["Client.PR<br/><small>internal/gh/gh.go:228</small>"]
  end
  subgraph g23["internal/investigate/digest.go"]
    n73["Bundle.Digest<br/><small>internal/investigate/digest.go:17</small>"]
  end
  subgraph g24["internal/investigate/investigate.go"]
    n74["Investigator.Run<br/><small>internal/investigate/investigate.go:149</small>"]
  end
  n0 --> n1
  n0 --> n2
  n0 -.->|?| n3
  n0 --> n4
  n0 --> n5
  n0 --> n6
  n0 --> n7
  n0 --> n8
  n0 --> n9
  n0 --> n10
  n0 -.->|registers| n11
  n0 --> n12
  n0 --> n13
  n0 --> n14
  n0 --> n15
  n0 --> n16
  n0 --> n17
  n0 --> n18
  n0 --> n19
  n1 --> n20
  n6 --> n21
  n7 -.->|?| n22
  n7 --> n8
  n8 --> n23
  n8 --> n24
  n12 -.->|?| n22
  n12 --> n25
  n12 --> n26
  n12 --> n27
  n12 --> n28
  n12 --> n29
  n12 --> n30
  n12 --> n31
  n12 --> n32
  n12 --> n33
  n12 --> n34
  n12 -.->|registers| n35
  n12 --> n36
  n12 --> n37
  n13 -.->|?| n38
  n13 --> n39
  n13 --> n40
  n13 --> n41
  n18 --> n17
  n21 --> n3
  n23 --> n24
  n25 --> n42
  n27 --> n42
  n28 --> n43
  n28 --> n44
  n28 --> n45
  n28 --> n46
  n28 --> n25
  n28 -.->|registers| n47
  n28 -.->|registers| n48
  n28 --> n49
  n28 --> n50
  n28 --> n51
  n28 --> n52
  n28 --> n53
  n28 --> n33
  n28 --> n34
  n28 --> n54
  n29 --> n46
  n29 --> n53
  n30 -.->|??| n55
  n30 -.->|??| n56
  n30 --> n3
  n30 --> n57
  n30 --> n58
  n30 --> n59
  n30 --> n53
  n30 --> n60
  n30 --> n61
  n31 --> n62
  n32 --> n22
  n32 --> n27
  n32 --> n63
  n32 -.->|?| n64
  n33 --> n65
  n36 --> n66
  n38 -.->|??| n67
  n38 --> n68
  n38 --> n69
  n38 -.->|??| n70
  n38 -.->|?| n3
  n39 --> n22
  n39 --> n71
  n39 -.->|?| n72
  n39 -.->|?| n73
  n39 -.->|?| n74
  n39 --> n3
  n39 --> n75
  n39 --> n76
  n39 --> n53
  n39 --> n77
  n39 --> n78
  n40 --> n58
  n40 --> n53
  n40 --> n79
  n47 --> n3
  n47 --> n25
  n47 --> n34
  n48 -.->|?| n74
  n48 --> n3
  n48 --> n58
  n48 --> n59
  n48 --> n53
  n48 --> n61
  n48 --> n34
  n49 --> n22
  n49 --> n27
  n52 --> n27
  n54 --> n53
  n54 --> n34
  n55 --> n22
  n55 --> n71
  n60 --> n55
  n60 --> n22
  n60 --> n71
  n60 --> n3
  n63 -.->|??| n71
  n68 --> n69
  n72 --> n69
  n72 -.->|?| n3
  n73 -.->|?| n22
  n74 --> n71
  n75 --> n11
  n76 --> n22
  n76 --> n3
  n76 --> n53
  n76 --> n77
  n76 --> n78
  n76 --> n63
  n77 --> n3
  n77 --> n58
  n77 --> n11
  n77 --> n59
  n77 --> n53
  n78 --> n22
  n79 --> n3
  t0["+1 more"]:::faint
  n40 -.- t0
  t1["+7 more"]:::faint
  n43 -.- t1
  t2["+7 more"]:::faint
  n44 -.- t2
  t3["+6 more"]:::faint
  n45 -.- t3
  t4["+2 more"]:::faint
  n47 -.- t4
  t5["+2 more"]:::faint
  n48 -.- t5
  t6["+3 more"]:::faint
  n51 -.- t6
  t7["+3 more"]:::faint
  n54 -.- t7
  t8["+4 more"]:::faint
  n62 -.- t8
  t9["+14 more"]:::faint
  n63 -.- t9
  t10["+13 more"]:::faint
  n65 -.- t10
  t11["+2 more"]:::faint
  n70 -.- t11
  t12["+3 more"]:::faint
  n72 -.- t12
  t13["+6 more"]:::faint
  n73 -.- t13
  t14["+17 more"]:::faint
  n74 -.- t14
  t15["+2 more"]:::faint
  n75 -.- t15
  t16["+3 more"]:::faint
  n76 -.- t16
  t17["+3 more"]:::faint
  n77 -.- t17
  t18["+4 more"]:::faint
  n79 -.- t18
  classDef faint fill:#eee,stroke:#bbb,color:#777
```
