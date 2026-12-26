---
title: 演習
---

::: exercise exr:idty-j-type {level=1}
$A = \mathbb{N}$と動機の$C\,x\,y\,p = \mathrm{Id}_{\mathbb{N}}(y, x)$には@def:idty-jの定数Jの型を書きます。基本ケース $c$ は何の項でなければなりませんか?
:::

::: exercise exr:idty-sym {level=1}
J の基底形式と基点 $x$ を使用して、経路帰納法によって対称性をもう一度証明します。動機と基本ケースを示し、$\mathrm{sym}(\mathrm{refl}_x) \equiv \mathrm{refl}_x$ がこの定義にも当てはまることを確認してください。
:::

::: exercise exr:idty-transport-refl {level=1}
各ファミリー $P$ および各 $u : P\,a$ の $\mathrm{transport}^P(\mathrm{refl}_a, u) \equiv u$ を表示します。このステップではセクション 11.2 のどのルールが使用されますか?
:::

::: exercise exr:idty-ap-refl {level=1}
パス帰納法により、各パス $p : \mathrm{Id}_A(x, y)$ の $\mathrm{ap}_{\mathrm{id}}(p) = p$ を示します。 $p$が変数の場合、$\equiv$で方程式は成り立ちますか?
:::

::: exercise exr:idty-assoc {level=2}
最初のパスで帰納法によって $\mathrm{trans}$ を定義し、$\mathrm{trans}(\mathrm{refl}_x, q) \equiv q$ とし、この定義の結合性を証明します。
:::

::: exercise exr:idty-ap-trans {level=2}
@prop:idty-trans と同様に $\mathrm{trans}$ を使用して、$q$ の代わりに $p$ で帰納法によって $\mathrm{ap}_f(\mathrm{trans}(p, q)) = \mathrm{trans}(\mathrm{ap}_f(p), \mathrm{ap}_f(q))$ を証明します。基本的なケースで何が問題になっているのでしょうか?それをどのように修復しますか?
:::

::: exercise exr:idty-k-uip {level=2}
$A$ の公理 K が、各ループ $p : \mathrm{Id}_A(x, x)$ に対して $\mathrm{Id}(p, \mathrm{refl}_x)$ が成り立つことを意味することを示します。次に、K を使用せずに、この事実から $A$ の UIP を導出します。
:::

::: exercise exr:idty-contr-prop {level=2}
縮約可能な型が命題であることを示します。$\mathrm{isContr}(A)$ から $\mathrm{isProp}(A)$ の項を構築します。
:::

::: exercise exr:idty-groupoid-left {level=3}
最初のパスでの帰納法により、$\mathrm{trans}'$ を @exr:idty-assoc の推移性とします。 $\mathrm{trans}'$ に対する @thm:idty-groupoid の法則をすべて証明してください。 $\equiv$ では現在どの法則が適用されますか?次に、すべての $p$ および $q$ について $\mathrm{trans}(p, q) = \mathrm{trans}'(p, q)$ を証明します。
:::

::: exercise exr:idty-loops {level=3}
ある時点で @thm:idty-k-uip をその形式で証明します。$x : A$ の場合、公理 K は、$x$ の各ループが $\mathrm{refl}_x$ と等しい場合に限り、すべてのファミリーの $x$ で成り立ちます。これがすべての点で成立する場合、$A$ の UIP が続くことも示します。
:::

::: exercise exr:idty-bool-equivs-tt {level=3}
@def:idty-equivalence と同様に $\mathrm{Bool} \simeq \mathrm{Bool}$ を使用し、関数拡張性を使用して、型理論で @prop:idty-bool-equivs を証明します。 $\mathrm{biinv}(f)$ が命題であることをどこで使用するか言ってください。
:::

::: exercise exr:idty-not-lean-general {level=3 lean=true}
@thm:idty-not-lean を一般化します。`α : Type` が `e ≠ Equiv.refl α` と同等の `e : α ≃ α` を持つようにし、`ua` がすべての `e` について `Equiv.cast (ua e) = e` を満たすようにします。 `False` を紙とLeanで証明します。
:::

::: lean exr:idty-not-lean-general
:::

::: exercise exr:idty-groupoid-interpretation {level=4}
[@hofmann1998] と読んでください。グループイド $G$ として解釈される閉じた型の場合、$\mathrm{Id}$、$\mathrm{refl}$、および J の解釈を記述し、J の計算規則を確認します。次に、UIP がユニバースに対して失敗することを示します。
:::

::: exercise exr:idty-hott-paths {level=4}
$p : \mathrm{Id}_A(a, b)$ および $c : A$ とし、$q$ を 3 つのケースの $\mathrm{Id}_A(c, a)$、$\mathrm{Id}_A(a, c)$、および $\mathrm{Id}_A(a, a)$ のパスとします。 3 つのパス $\mathrm{transport}^{\lambda x.\,\mathrm{Id}(c, x)}(p, q) = \mathrm{trans}(q, p)$、$\mathrm{transport}^{\lambda x.\,\mathrm{Id}(x, c)}(p, q) = \mathrm{trans}(\mathrm{sym}(p), q)$、$\mathrm{transport}^{\lambda x.\,\mathrm{Id}(x, x)}(p, q) = \mathrm{trans}(\mathrm{sym}(p), \mathrm{trans}(q, p))$ を証明します。 [@hottbook2013] のセクション 2.11 と比較してください。
:::

::: exercise exr:idty-compute-laws {level=2 compute=true}
`idty -laws` を実行し、`trans_refl` のトレースが `δ trans` で始まり、他のトレースが 2 つの β ステップで始まる理由を説明してください。次に、定理としての `sym` の計算ルールを確認します。`idty -check` および `-type` を使用して、`λ(α : Type). λ(x : α). Id.refl (Id α x x) (Id.refl α x)` 項を型 `Π(α : Type). Π(x : α). Id (Id α x x) (sym α x x (Id.refl α x)) (Id.refl α x)` に対して確認し、トレースを読み取ります。
:::

::: exercise exr:idty-compute-whnf {level=2 compute=true}
`idty -whnf` を使用して、`transport Nat (λ(n : Nat). Id Nat n n) 2 2 (Id.refl Nat 2) (Id.refl Nat 2)`、`trans Nat 1 1 1 (Id.refl Nat 1) (Id.refl Nat 1)`、および `ap Nat Bool (λ(n : Nat). Bool.true) 3 3 (Id.refl Nat 3)` を計算します。それぞれのステップを数えて、最後の結果がまだ β-redex を保持している理由を述べてください。
:::

::: exercise exr:idty-lean-transport {level=2 lean=true}
Leanでは、`fun x _ => P x` を動機とする `Eq.rec` によって `transport P h u` を定義します。 `rfl` によって `transport P rfl u = u` を証明し、@prop:idty-transport の第 2 法則を証明し、`rfl` によって `transport P h u = h ▸ u` が成り立つことを示します。
:::

::: lean exr:idty-lean-transport
:::

::: exercise exr:idty-lean-bool {level=2 lean=true}
Leanでは、`Equiv.ext` とセクション 11.7 の定理 `bool_equivs` を使用して、各 `e : Bool ≃ Bool` の `e.trans e = Equiv.refl Bool` を証明します。これは、@fig:idty-bool の 2 つのループについて何を示していますか?
:::

::: lean exr:idty-lean-bool
:::
