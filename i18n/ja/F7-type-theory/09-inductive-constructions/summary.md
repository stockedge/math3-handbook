---
title: 概要
---

- 帰納的構文の微積分は、$\mathrm{Sort}\,u$ の種類、定義と帰納的宣言のグローバル環境、δ ステップと ι ステップ (@fig:cic-opening、@fig:cic-family) を備えた構文の微積分です。 Coq と Lean はその 2 つのバージョンです。
- 判定 $\mathcal{E}; \Gamma \vdash t : A$ には環境とコンテキスト (@def:cic-environment) があります。 Π 型はレベル $\mathrm{imax}(u, v)$ を持つため、`Prop` は述語的であり、変換は β、δ、ι、η (@def:cic-judgement、@fig:cic-conversion) によって生成されます。
- 宣言が適切に型指定され、パラメーターが均一で、厳密に正であり、そのユニバース (@def:cic-inductive) に適合する場合、宣言は許容されます。相互タイプはインデックス上の 1 つのファミリー (@prop:cic-mutual)、ネストされたタイプは相互タイプ (@def:cic-nested、@thm:cic-nested-reduction、@fig:cic-nested) です。
- Coq はガード条件 (@def:cic-guard、@fig:cic-guard) によってフィックスポイントをチェックし、Lean はリカーサーのみを認識します。それぞれを他方と書き込むことができます (@prop:cic-recursor-guard)。
- リダクションはコンフルエント (@thm:cic-confluence) で型を維持し (@thm:cic-subject-reduction)、型は変換まで一意です (@prop:cic-unique-type)。 Werner の正規化 (@thm:cic-sn) により、型チェックが決定可能になります (@thm:cic-decidable)。
- Go カーネルは型を推論し、ウィークヘッド正規形にリダクションし、遅延δリダクション (@alg:cic-kernel、@alg:cic-whnf、@alg:cic-defeq、@fig:cic-kernel) による変換をテストします。変換により$n + 0 = n$を受け入れ、$0 + n = n$(@prop:cic-nat-add、@fig:cic-trace)を拒否し、健全(@prop:cic-kernel-sound)します。
- Leanでは、定義上の等価性は推移的ではなく (@prop:cic-transitivity、@fig:cic-transitivity)、型付き項には正規形がありません (@prop:cic-abel-coquand)。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathcal{E}$ |公理、定義、帰納的宣言のグローバル環境 | @sec:cic-rules |
| $\mathcal{E}; \Gamma \vdash t : A$ | $t$ は、コンテキスト $\Gamma$ を持つ環境 $\mathcal{E}$ でタイプ $A$ を持ちます。 @sec:cic-rules |
| $\mathrm{Sort}\,u$ | $\mathrm{Prop} = \mathrm{Sort}\,0$ および $\mathrm{Type}\,u = \mathrm{Sort}\,(u+1)$ を使用した $u$ レベルでの並べ替え | |
| $\mathrm{imax}(u, v)$ | Π 型のレベル: $v = 0$ の場合は 0、それ以外の場合は $\max(u, v)$ | |
| $c \to_\delta t$ |定義 $c := t$ | を展開するδステップ|
