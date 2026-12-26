---
title: 概要
---

- 後続の $\Gamma \Rightarrow C$ には、左側に複数の式があり、右側に 1 つの式があります (@def:cutel-sequent)。微積分 LJ には、結合語ごとに右ルールと左ルールがあり、構造ルールはありません (@def:cutel-lj、@alg:cutel-lj)。
- 弱化と収縮は許容され、高さを維持します。また、ほとんどのルールは反転できます (@lem:cutel-weaken、@prop:cutel-inversion、@thm:cutel-admissible)。カット ルールでは補題 (@def:cutel-cut) が使用されます。
- LJ + Cut の証明用語と導出は相互に変換されます。主要部分が変数ではない消去法はカットとなり、カットフリーの導出により正規項 (@thm:cutel-translation) が得られます。
- すべてのカットを削除できます (@thm:cutel-hauptsatz、@lem:cutel-cut、@fig:cutel-principal、@alg:cutel-eliminate) が、サイズは指数関数的に増加する可能性があります (@prop:cutel-growth、@fig:cutel-growth)。
- カットフリー導出には、一貫性を与える部分式プロパティ (@prop:cutel-subformula)、論理和プロパティ (@prop:cutel-disjunction)、決定可能性 (@prop:cutel-decidable)、およびクレイグ補間 (@thm:cutel-interpolation) があります。
- LJ での検索はループ (@fig:cutel-loop) することができます。微積分 G4ip には、マルチセット順序で結論よりも小さい前提があるため、検索が停止します (@def:cutel-g4ip、@thm:cutel-g4ip-terminates、@alg:cutel-g4ip)。 LJ (@prop:cutel-g4ip-equivalent) と同じシーケンスを派生し、Lean の `itauto` がそれを実行します。
- LK では、右側にいくつかの公式が使用でき、古典的なトートロジーが導き出されます。そのルールはすべて反転可能であるため、その検索によって真実が決定され、LK のカット除去が続きます (@alg:cutel-lk、@thm:cutel-lk)。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\Gamma \Rightarrow C$ |左側が $\Gamma$、右側が $C$ のシーケンス | |
| $h^*(\Gamma \Rightarrow C)$ |シーケンスの派生の最小の高さ | @sec:cutel-consequences |
| $\top$ |式 $\bot \to \bot$ | |
| $w(A)$ |式の重み | @sec:cutel-g4ip |
| $N \prec M$ |重みのマルチセット順序 | @sec:cutel-g4ip |
| $\Gamma \Rightarrow \Delta$ | LK のシーケンス、右側にマルチセット | @sec:cutel-lk |
