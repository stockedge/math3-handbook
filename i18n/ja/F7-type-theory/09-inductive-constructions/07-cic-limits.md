---
title: 「ルールで決められないこと」
---

@thm:cic-decidable には正規化と合流が必要です。このセクションでは、変換テストの時間、Leanにおける定義上の等価性の推移性、Leanにおける正規化という、コストがかかりすぎるか失敗する 3 つの場所を示します。

まず、時間です。変換テストは計算を行うため、計算と同じくらい時間がかかることがあります。システム T は、ペアノ算術が合計を証明する関数 (@thm:indt-system-t-pa)、その中のアッカーマン関数、およびそのような関数に対する $f\,k = m$ の `rfl` による証明を定義し、$f$ は $f\,k$ を計算する必要があります。 Lean のカーネルは、バイナリの数値に対して `Nat.add`、`Nat.mul`、およびその他のいくつかの関数を計算します。これにより、数値のコストが削除されますが、一般的にはそうではありません。

第二に、推移性です。 Lean は、1 つの命題の 2 つの証明を定義上同等にし、命題 `Acc r x` または @prop:indt-acc をあらゆる種類に消去させます。これらを組み合わせると、Leanの定義上の等価性は推移的ではなくなりますが、@def:cic-judgement の $\equiv$ は合同であり推移的になります。 $F : (x : \alpha) \to ((y : \alpha) \to r\,y\,x \to \mathrm{Acc}\,r\,y) \to ((y : \alpha) \to r\,y\,x \to \mathrm{Nat}) \to \mathrm{Nat}$、点 $x$、変数 $h : \mathrm{Acc}\,r\,x$ をとり、$f\,F\,x\,p$ を動機 $\lambda \_\,\_.\,\mathrm{Nat}$ を持つ $\mathrm{Acc.rec}\,F\,p$ とします。しましょう
$$ a = f\,F\,x\,h, \qquad b = f\,F\,x\,(\mathrm{Acc.intro}\,x\,h'), \qquad c = F\,x\,h'\,(\lambda y\,q.\,f\,F\,y\,(h'\,y\,q)), $$
ここで、$h' = \lambda y\,q.\,\mathrm{Acc.inv}\,h\,q$ は、$x$ より下のポイントのアクセス可能性の証明を示します。

::: proposition prop:cic-transitivity (Definitional equality in Lean is not transitive, after Carneiro) {lean="none: the statement is about the checks that Lean accepts, which a statement in Lean cannot express"}
Lean理論では、証明無関係による $a \equiv b$ とδステップとιステップによる $b \equiv c$ ですが、Leanは $a \equiv c$ を受け入れません。証明の無関係性を伴う定義上の等価性、つまり @def:cic-judgement の外のルールは、Leanが [@carneiro2019] と定義しているため、決定できません。
:::

Lean 4.36.0 では最初の部分が示されています。上記の `f` では、`f F x h = f F x (Acc.intro x fun _ hy => Acc.inv h hy)` は `rfl` によって受け入れられ、`b` と `c` の方程式も受け入れられます。 `f F x h = c` の場合、応答は次のとおりです。

```text
error: Not a definitional equality: the left-hand side
  f F x h
is not definitionally equal to the right-hand side
  F x ⋯ fun y hy => f F y ⋯
```

2 つの証明の `Eq.trans` は、定義ではなく定理として方程式を証明します。このチェックでは、引数によって $a$ と $b$ を比較します。`f`、$h$、$\mathrm{Acc.intro}\,x\,h'$ の両方の適用は、1 つの命題の証明です。 $a$ を $c$ と比較するには、$a$ を削減する必要があり、その中のリカーサーは変数 $h$ にスタックされます。ステップを実行するために $h$ を $\mathrm{Acc.intro}\,x\,h'$ に変換するカーネルは、同じことを $h'\,y\,q$ とその内部の証明に対して際限なく行います。 @fig:cic-transitivity は 3 つの項を描画します。 Carneiro は Lean 3 [@carneiro2019] の決定不可能性を証明し、Lean 4 は例の 2 つのルールを維持します。

::: figure fig:cic-transitivity {fig=f7-cic-transitivity width=1.0}
Leanの定義上の同等性が推移的でない 3 つの項。 $h$ と $\mathrm{Acc.intro}\,x\,h'$ は同じ命題を証明するため、用語 $a$ と用語 $b$ は証明の無関係により等しいです。項 $b$ と項 $c$ は、δ ステップと ι ステップだけ等しくなります。 $a$ のリカーサーが変数 $h$ でスタックしているため、Leanは $a \equiv c$ を拒否します。
:::

第三に、正規化です。 @thm:cic-sn では、分類 $*$ は定義上、無関係であるという証明はありません。 Lean にはそれがあり、`Prop` には等価性があり、その再帰関数は $a \equiv b$ と同じように任意の証明 $h : a = b$ を計算します。

::: proposition prop:cic-abel-coquand (Failure of normalization, after Abel and Coquand) {lean="none: the term with no normal form needs a calculus with an impredicative Prop and a proof-irrelevant equality, which is not defined in Lean"}
Leanのように、命題の述語的ソート `Prop` と証明に無関係な等式を伴う型理論では、正規形 [@abel2020] を持たない型付き項が存在します。
:::

この用語は、型の同等性の決定器を備えたシステム F の正規形を持たないジラールの用語を適応させたものです。したがって、Leanのカーネルは完全ではありません。変換のテストが終了しない判断が保持されています。これらの用語は一貫性に触れません。カルネイロは、モデル [@carneiro2019] によって、アクセスできない基数を使用した集合論に対してLean 3 が一貫していることを証明しました。しかし、Leanでの変換テストが常に停止するという定理はありません。
