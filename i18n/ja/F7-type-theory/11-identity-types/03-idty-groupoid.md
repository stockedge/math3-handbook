---
title: 「パスはグループを形成します」
---

平等性は対称的かつ推移的であり、Leanではこれらは定理 `Eq.symm` と `Eq.trans` です。 ID タイプの場合、それらはパス上の操作であり、それらの法則はより高いレベルのパスに適用されます。それぞれにパス帰納法による証明があり、各証明はカーネルがチェックする項です。

::: proposition prop:idty-symm (対称性)
$\mathrm{sym}(\mathrm{refl}_x) \equiv \mathrm{refl}_x$ に対して $\mathrm{sym} : \Pi x\,y{:}A.\,\mathrm{Id}_A(x, y) \to \mathrm{Id}_A(y, x)$ という用語があります。
:::

::: proof
動機 $C\,x\,y\,p = \mathrm{Id}_A(y, x)$ によるパス誘導による。 $C\,x\,x\,\mathrm{refl}_x = \mathrm{Id}_A(x, x)$ のケースには $\mathrm{refl}_x$ という用語があります。したがって、$\mathrm{sym}(p) = \mathrm{J}_C(\lambda x.\,\mathrm{refl}_x, x, y, p)$、J の計算規則は $\mathrm{sym}(\mathrm{refl}_x) \equiv \mathrm{refl}_x$ となります。 ∎
:::

::: lean prop:idty-symm
:::

ここと以下では、パスから読み取れるエンドポイントを省略し、$\mathrm{sym}\,x\,y\,p$ の代わりに $\mathrm{sym}(p)$ と書き込みます。

::: proposition prop:idty-trans (推移性)
各 $p : \mathrm{Id}_A(x, y)$ には、$\mathrm{trans}(p, \mathrm{refl}_y) \equiv p$ を含む $\mathrm{trans} : \Pi x\,y\,z{:}A.\,\mathrm{Id}_A(x, y) \to \mathrm{Id}_A(y, z) \to \mathrm{Id}_A(x, z)$ という用語があります。
:::

::: proof
$x$ と $p : \mathrm{Id}_A(x, y)$ を修正し、ベース ポイント $y$ と動機 $C\,w\,q = \mathrm{Id}_A(x, w)$ を使用して、2 番目のパス $q$ でベース パス誘導を使用します。 $C\,y\,\mathrm{refl}_y = \mathrm{Id}_A(x, y)$ のケースには $p$ という用語があります。したがって、$\mathrm{trans}(p, q)$ は $\mathrm{Id.rec}$ を $p$ と $q$ に適用したもので、計算ルールは $\mathrm{trans}(p, \mathrm{refl}_y) \equiv p$ となります。 ∎
:::

::: lean prop:idty-trans
:::

定義では、$q$ の帰納法が選択されます。 $p$ の帰納法では、代わりに $\mathrm{trans}(\mathrm{refl}_x, q) \equiv q$ を使用する 2 番目の項が得られ、両方の帰納法では、両方のパスが $\mathrm{refl}$ である場合にのみ計算される 3 番目の項が得られます。この 3 つは、パス誘導によりパスまでは等しくなりますが、$\equiv$ までは等しくありません。私たちの選択により、$q$ が変数の場合、$\mathrm{trans}(\mathrm{refl}_x, q)$ はスタックし、カーネルは $\mathrm{Id}(\mathrm{trans}(\mathrm{refl}_x, q), q)$ の証明として $\mathrm{refl}$ を受け入れることを拒否します。この方程式には独自の証明が必要です。

::: theorem thm:idty-groupoid (グループイドの法則)
すべての $p : \mathrm{Id}_A(w, x)$、$q : \mathrm{Id}_A(x, y)$、および $r : \mathrm{Id}_A(y, z)$ にはパスがあり、それぞれが ID タイプの ID タイプの用語です。

1. $\mathrm{trans}(p, \mathrm{refl}_x) = p$ および $\mathrm{trans}(\mathrm{refl}_w, p) = p$;
2. $\mathrm{trans}(p, \mathrm{sym}(p)) = \mathrm{refl}_w$ および $\mathrm{trans}(\mathrm{sym}(p), p) = \mathrm{refl}_x$;
3. $\mathrm{sym}(\mathrm{sym}(p)) = p$;
4. $\mathrm{trans}(p, \mathrm{trans}(q, r)) = \mathrm{trans}(\mathrm{trans}(p, q), r)$。

ここで、2 つのパスの $u = v$ $u, v : \mathrm{Id}_A(a, b)$ は、タイプ $\mathrm{Id}_{\mathrm{Id}_A(a, b)}(u, v)$ を表します。
:::

::: proof
法則 1 の最初の方程式は $\equiv$ (@prop:idty-trans) で成り立つので、$\mathrm{refl}_p$ で証明されます。他の各方程式は、1 つのパスでのパス帰納法によって証明され、他の方程式は固定されます。各ケースで、計算ルールは基本ケースをパスの $\mathrm{refl}$ に還元します。

$\mathrm{trans}(\mathrm{refl}_w, p) = p$ の場合は、基点 $w$ および動機 $C\,v\,s = \mathrm{Id}(\mathrm{trans}(\mathrm{refl}_w, s), s)$ を使用して、$p$ の基底誘導を使用します。基本ケースでは $\mathrm{trans}(\mathrm{refl}_w, \mathrm{refl}_w) \equiv \mathrm{refl}_w$、したがって $C\,w\,\mathrm{refl}_w \equiv \mathrm{Id}(\mathrm{refl}_w, \mathrm{refl}_w)$、つまり $\mathrm{refl}_{\mathrm{refl}_w}$ という用語が含まれます。

2 の法則については、$p$ の法則を記述する動機を使用して $p$ に帰納法を使用します。基本ケースでは $\mathrm{sym}(\mathrm{refl}_w) \equiv \mathrm{refl}_w$ と $\mathrm{trans}(\mathrm{refl}_w, \mathrm{refl}_w) \equiv \mathrm{refl}_w$ なので、両側は $\mathrm{refl}_w$ になります。法則 3 も同じです: $\mathrm{sym}(\mathrm{sym}(\mathrm{refl}_w)) \equiv \mathrm{refl}_w$。

法則 4 では、$p$ と $q$ を修正し、基点 $y$ を使用して $r$ に基底帰納法を使用します。基本ケースでは、左側は $\mathrm{trans}(p, \mathrm{trans}(q, \mathrm{refl}_y)) \equiv \mathrm{trans}(p, q)$、右側は $\mathrm{trans}(\mathrm{trans}(p, q), \mathrm{refl}_y) \equiv \mathrm{trans}(p, q)$ です。つまり、$\mathrm{refl}_{\mathrm{trans}(p, q)}$ がそれを証明しています。 ∎
:::

::: lean thm:idty-groupoid
:::

法則はグループイド、つまり各矢印が逆向きを持つ圏の法則です。 $A$ の点はオブジェクト、パスは矢印、$\mathrm{trans}$ は合成、$\mathrm{refl}$ は恒等、$\mathrm{sym}$ は反転です。 @fig:idty-groupoidが描いてます。しかし、法則は項方程式としてではなく経路を保持しており、これらの経路は次のレベルの経路までの法則を満たします。小道と小道の間の小道は、頂上のない塔を形成します。構造は、より高次のグループイドである ∞ グループイドです。ラムズデイン、そして独立してファン デン バーグとガーナーは、Martin-Löf 型理論の各タイプが [@lumsdaine2010; @vandenberg2011] のような構造を持っていることを証明しました。

::: figure fig:idty-groupoid {fig=f7-idty-groupoid width=1.0}
パスの絵としてのグループイドの法則。左: $w$ から $x$ への $p$ と、$x$ から $y$ への $q$ は、$w$ から $y$ への $\mathrm{trans}(p, q)$ を与えます。中央: $p$ と $\mathrm{sym}(p)$ が行き来し、それらの複合は、パス間のパスによって $\mathrm{refl}_w$ に結合された $w$ のループです。右: 連続する 3 つのパス $p$、$q$、$r$、およびそれらを構成する 2 つの方法間の結合パス。
:::

関数はパスに作用します。 $f : A \to B$ の場合、J を動機 $\mathrm{Id}_B(f\,x, f\,y)$ に適用します。

::: proposition prop:idty-ap (関数はパスに作用します)
$f : A \to B$ には、$\mathrm{ap}_f(\mathrm{refl}_x) \equiv \mathrm{refl}_{f\,x}$ を伴う $\mathrm{ap}_f : \Pi x\,y{:}A.\,\mathrm{Id}_A(x, y) \to \mathrm{Id}_B(f\,x, f\,y)$ という用語があります。 $p : \mathrm{Id}_A(x, y)$ および $q : \mathrm{Id}_A(y, z)$ には、パス $\mathrm{ap}_f(\mathrm{trans}(p, q)) = \mathrm{trans}(\mathrm{ap}_f(p), \mathrm{ap}_f(q))$ および $\mathrm{ap}_f(\mathrm{sym}(p)) = \mathrm{sym}(\mathrm{ap}_f(p))$ があります。
:::

::: proof
この用語は、動機 $\mathrm{Id}_B(f\,x, f\,y)$ と基本ケース $\mathrm{refl}_{f\,x}$ を備えた $\mathrm{J}$ です。最初のパスでは、$p$ を修正し、$q$ に基づいた帰納法を使用します。基本ケースでは、$\mathrm{trans}(p, \mathrm{refl}_y) \equiv p$ と $\mathrm{ap}_f(\mathrm{refl}_y) \equiv \mathrm{refl}_{f\,y}$ なので、両側が $\mathrm{ap}_f(p)$ に減ります。 2 番目の場合、$p$ で帰納法を使用します。両側が $\mathrm{refl}_{f\,x}$ に減少します。 ∎
:::

::: lean prop:idty-ap
:::

したがって、$f$ はグループイドの関手であり、$\mathrm{ap}_f$ に対するLeanの名前は `congrArg f` です。最後の操作では、パスに沿って項を、ファミリーのある点上のファイバーから別の点上のファイバーまで移動します。

::: definition def:idty-transport (輸送)
$P : A \to \mathrm{Type}$ を家族にしましょう。 **パスに沿った輸送** は用語です
$$ \mathrm{transport}^P : \Pi x\,y{:}A.\,\mathrm{Id}_A(x, y) \to P\,x \to P\,y, $$
動機 $\lambda y\,p.\,P\,y$ および基本ケース $u$ を使用したベース パス誘導によって、固定 $u : P\,x$ に対して定義されます。 $\mathrm{transport}^P(p, u)$と書きます。
:::

::: lean def:idty-transport
:::

::: proposition prop:idty-transport (輸送法)
$u : P\,x$、$p : \mathrm{Id}_A(x, y)$、$q : \mathrm{Id}_A(y, z)$の場合:

1. $\mathrm{transport}^P(\mathrm{refl}_x, u) \equiv u$;
2. パス $\mathrm{transport}^P(\mathrm{trans}(p, q), u) = \mathrm{transport}^P(q, \mathrm{transport}^P(p, u))$ があります。
3. 道があります
$$ \begin{aligned} \mathrm{transport}^P(\mathrm{sym}(p), \mathrm{transport}^P(p, u)) &= u, \\ \mathrm{transport}^P(p, \mathrm{transport}^P(\mathrm{sym}(p), v)) &= v \end{aligned} $$
$v : P\,y$ の場合、$\mathrm{transport}^P(p, {-})$ はパスまでの逆になります。
:::

::: proof
パート 1 は計算ルールです。パート 2 では、$p$ を修正し、$q$ に基づいた誘導を使用します。基本ケースでは、両側は $\mathrm{transport}^P(p, u)$ に減ります。パート 3 の各パスについて、モチーフに $u$ または $v$ を使用して $p$ で誘導を使用します。基本ケースでは、両側は $u$ または $v$ に減少します。 ∎
:::

::: lean prop:idty-transport
:::

@fig:idty-transport は、$A$ 上にファミリをファイバーの列として描画します。 $x$ 上のファイバー内の点 $u$ は、$p$ に沿って $y$ 上のファイバーに移動します。輸送はライプニッツの法則であり、関数として等しいものには等しいものを置くことができます。$x$ が $P$ というプロパティを持っているという証明は、$y$ がそれを持っているという証明になります。

::: figure fig:idty-transport {fig=f7-idty-transport width=1.0}
家族での移動。以下は、$x$ から $y$ までのパス $p$ を持つ基本タイプ $A$ です。上は、$P$ ファミリで、$x$ 上のファイバー $P\,x$ と、$y$ 上のファイバー $P\,y$ を備えています。 $P\,x$ の点 $u$ は、$p$ のリフトに沿って、$P\,y$ の点 $\mathrm{transport}^P(p, u)$ まで移動します。
:::

## カーネルの法則

操作と法則は用語なので、第 9 章のカーネルがそれらをチェックします。パッケージ `examples/F7/idty` は、それらをカーネルの表記法で保持します。

::: algorithm alg:idty-paths (The groupoid operations as checked terms) {lean="none: the kernel of Chapter 9 has no inductive declarations, so the terms cannot be checked by it"}
入力: @alg:idty-j の環境。出力: `sym`、`trans`、`ap`、`transport` の定義、および @thm:idty-groupoid の各法則と @prop:idty-ap の最初のパスのチェックされた証明。

1. 上記の証明の動機と基本ケースを使用して、`Id.rec.{1}` を 1 回使用して各操作を定義し、本体をそのタイプに対してチェックします。
2. 法則ごとに、ステートメントをタイプとして、証明を用語として記述します。最初の法則についてはパスの `Id.refl` を、他の法則については証明の動機を含む `Id.rec.{1}` を記述します。
3. 各プルーフをステートメントと照合してチェックし、チェックの変換を出力します。
:::

コマンド `idty -laws` はアルゴリズムを実行し、各小切手の各変換を完全に出力します。 `Id.rec` による証明には 2 つの変換が必要です。 1 つ目では、タイプが `Id (Id α x x) (Id.refl α x) (Id.refl α x)` または類似の証明の基本ケースが、基点の動機と一致する必要があります。 2 つ目は、2 つの β ステップによって、終点の動機とステートメントを照合します。パッケージのテスト `Example_laws` は、各法則の最初の変換のステップを出力します。

```text
trans_refl true: δ trans, β, β, β, β, β, β, ι Id.rec
refl_trans true: β, β, δ trans, β, β, β, β, β, β, ι Id.rec
trans_sym  true: β, β, δ trans, β, β, β, β, β, β, δ sym, β, β, β, β, ι Id.rec, ι Id.rec
sym_trans  true: β, β, δ trans, β, β, β, β, β, β, ι Id.rec, δ sym, β, β, β, β, ι Id.rec
sym_sym    true: β, β, δ sym, β, β, β, β, δ sym, β, β, β, β, ι Id.rec, ι Id.rec
assoc      true: β, β, δ trans, β, β, β, β, β, β, ι Id.rec, δ trans, β, β, β, β, β, β, δ trans, β, β, β, β, β, β, ι Id.rec, δ trans, β, β, β, β, β, β
ap_trans   true: β, β, δ trans, β, β, β, β, β, β, ι Id.rec, δ ap, β, β, β, β, β, β, δ trans, β, β, β, β, β, β, δ ap, β, β, β, β, β, β, ι Id.rec, ι Id.rec, δ ap, β, β, β, β, β, β
```

`trans_sym` の行を読みます。 2 つの β ステップにより、動機が基点と `Id.refl α x` に適用されます。次に、カーネルは `trans` を展開し、それに 6 つの引数を与えます。 `trans` の ι ステップは、その大前提である `sym α x x (Id.refl α x)` を待機するため、カーネルは `sym` を展開し、ι ステップはそれを `Id.refl α x` に縮小します。次に、`trans` の ι ステップが起動します。現在、双方は同じ期間にあります。 `refl_trans` の場合、カーネルは、@prop:idty-trans の後のコメントにあるように、バインダーの下に応答 `Id (Id α x y) p p ≢ Id (Id α x y) (trans α x x y (Id.refl α x) p) p` を付けて、より短い証明 `Id.refl` も拒否します。

## Leanの交通機関

Leanは 3 つの名前で交通機関を持っています。 `cast : α = β → α → β` は、タイプ自体のファミリー内のトランスポートであり、$P\,X = X$、および `Eq.mpr : α = β → β → α` は、逆方向に読み取られたパスに沿って同じです。どちらも`Eq.rec`のアプリケーションです。ファミリ `P` および `h : a = b` の場合、`h ▸ u` という用語は、`h` に沿った `u : P a` の転送です。無駄のないプリント

```text
@cast : {α β : Sort u_1} → α = β → α → β
@Eq.mpr : {α β : Sort u_1} → α = β → β → α
```

そして、それぞれの `rfl` によって @prop:idty-transport の第一法則が成り立ちます。

Transport は、Leanの異種平等である `HEq` も説明します。 `a : α` および `b : β` の場合、タイプ `a = b` は $\alpha \equiv \beta$ でない限り整形式ではありませんが、タイプ `@HEq : {α : Sort u_1} → α → {β : Sort u_1} → β → Prop` の場合、`HEq a b` は整形式です。その 1 つのコンストラクターは `HEq.refl a : HEq a a` です。 `e : α = β` の場合、型が同じ場合、定理 `cast_eq_iff_heq` により `cast e a = b` と `HEq a b` が等価になり、`heq_iff_eq` により `HEq a b` と `a = b` が等価になります。 Lean 4.36.0 は、`HEq a b` を `a ≍ b` として出力します。パスを使用した型理論では、パスを介したパスと同じことを記述します。つまり、ファイバー内のエンドポイントを介した `transport h a` から `b` へのパスです。

::: check chk:idty-groupoid
1. 2 番目のパスで帰納法によって $\mathrm{trans}$ が定義されている場合、変数 $p$ に対して $\mathrm{trans}(p, \mathrm{refl})$ と $\mathrm{trans}(\mathrm{refl}, p)$ のどちらが $p$ に還元されますか?
2. $P$ がパスまでの定数ファミリー $\lambda x.\,B$ の場合、$\mathrm{transport}^P(p, u)$ とは何ですか?
:::
