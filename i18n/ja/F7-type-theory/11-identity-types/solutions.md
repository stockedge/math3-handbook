---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:idty-why
1. 方程式 $n + 0 = n$。加算は 2 番目の引数で再帰されるため、$n + 0$ は ι ステップで $n$ に減少し、両側は変換可能です。 $n$ が変数の場合、$0 + n$ という用語が表示されなくなります。
2. 動機 `fun x _ => P x`。証明を無視し、`x` でファイバーの種類を示します。
:::

::: answer chk:idty-rules
1. $C\,x\,y\,p = \mathrm{Id}_A(y, x)$ (@prop:idty-symm と同様、基本ケース $\lambda x.\,\mathrm{refl}_x$)。
2. `Prop` では、方程式の 2 つの証明はLeanの証明無関係により等しく、`Type` への消去には第 10 章のルールが必要になります。 `Type` では、この章のパスに必要なように、`Id α x y` の 2 つの項が異なる場合があり、`Id.rec.{1}` は特別な規則なしで `Type` に消去されます。
:::

::: answer chk:idty-groupoid
1. $\mathrm{trans}(p, \mathrm{refl})$ は、計算ルールにより $p$ になります。エリミネーターは $p$ を待機するため、$\mathrm{trans}(\mathrm{refl}, p)$ という用語はスタックします。
2. $u$です。 $\mathrm{refl}$ では両側が $u$ であるため、$p$、$\mathrm{transport}^{\lambda x.\,B}(p, u) = u$ のパス誘導によります。
:::

::: answer chk:idty-uip
1. $\lambda w\,q.\,\Pi p{:}\mathrm{Id}_A(x, w).\,\mathrm{Id}(p, q)$、基点は $x$。
2. 3 つの要素を含むセットの全単射ごとに 1 つずつ、計 6 つ。
:::

::: answer chk:idty-homotopy
1. 中心は $\mathrm{Unit}$ の 1 つのコンストラクターである $\star$ です。各 $x : \mathrm{Unit}$ について、$x$ の帰納により、$\mathrm{refl}_\star$ を持つ $\mathrm{Id}(\star, \star)$ へのパスが減少します。
2. `true`へ。その最初のコンポーネントは $\mathrm{transport}^{\lambda X.\,X}(\mathrm{refl}_{\mathrm{Bool}}, \cdot)$ で、これは計算ルールによる恒等式です。
:::

::: answer chk:idty-lean
1. `Equiv.refl Bool` の仮説は `Equiv.cast rfl = Equiv.refl Bool` となりますが、これは `rfl` によって真になります。双方が同意しているので、矛盾は生じません。
2. はい。 Univalence は $\mathrm{Bool} \simeq \mathrm{Bool}$ の要素を 2 つ与え、$\mathrm{Id}(\mathrm{Bool}, \mathrm{Bool})$ にも要素を 2 つ持たせます。Leanとの競合は、カウントからではなく、`Prop` の `Bool = Bool` から発生します。
:::

## ソリューション

::: solution exr:idty-j-type
種類は
$$ \Pi C{:}(\Pi x\,y{:}\mathbb{N}.\,\mathrm{Id}_{\mathbb{N}}(x, y) \to \mathrm{Type}).\,(\Pi x{:}\mathbb{N}.\,C\,x\,x\,\mathrm{refl}_x) \to \Pi x\,y{:}\mathbb{N}.\,\Pi p{:}\mathrm{Id}_{\mathbb{N}}(x, y).\,C\,x\,y\,p, $$
$A$ を $\mathbb{N}$ に設定します。指定された動機の場合、$c$ は $\Pi x{:}\mathbb{N}.\,\mathrm{Id}_{\mathbb{N}}(x, x)$ の項である必要があり、$\lambda x.\,\mathrm{refl}_x$ はその 1 つです。結果のタイプは $\Pi x\,y\,p.\,\mathrm{Id}_{\mathbb{N}}(y, x)$ で、$\mathbb{N}$ で対称になります。
:::

::: solution exr:idty-sym
$x$を修正。ベースとなるフォームには、$w : A$ および $q : \mathrm{Id}_A(x, w)$ のモチーフ $C\,w\,q$ が必要です。 $C\,w\,q = \mathrm{Id}_A(w, x)$ を取得してください。基本ケース $C\,x\,\mathrm{refl}_x = \mathrm{Id}_A(x, x)$ には $\mathrm{refl}_x$ という用語があります。したがって、$\mathrm{sym}(q)$ は $\mathrm{refl}_x$ と $q$ に適用されるエリミネーターであり、ベース形式の計算ルールは $\mathrm{sym}(\mathrm{refl}_x) \equiv \mathrm{refl}_x$ を与えます。これは、本体が 1 つの `Id.rec.{1}` である `examples/F7/idty` の `sym` という用語です。
:::

::: solution exr:idty-transport-refl
@def:idty-transport により、$\mathrm{transport}^P(p, u)$ は、動機 $\lambda y\,p.\,P\,y$ と基本ケース $u$ をもつ $p$ に基づくパス誘導になります。 $p = \mathrm{refl}_a$ では、ベース形式の計算規則 (セクション 11.2) により、すぐに $u$ が得られます。カーネルでは、これはセクション 11.2 のトレース `δ transport, β, β, β, β, β, β, ι Id.rec` です。δ ステップと 6 つの β ステップが定義を展開し、ι ステップが計算ルールです。
:::

::: solution exr:idty-ap-refl
動機 $C\,x\,y\,p = \mathrm{Id}(\mathrm{ap}_{\mathrm{id}}(p), p)$ でパス誘導を使用します。 $\mathrm{refl}_x$ では、計算ルールは $\mathrm{ap}_{\mathrm{id}}(\mathrm{refl}_x) \equiv \mathrm{refl}_x$ を与えるため、基本ケースは $\mathrm{refl}_{\mathrm{refl}_x}$ になります。変数 $p$ の場合、J がその大前提を待つため、項 $\mathrm{ap}_{\mathrm{id}}(p)$ がスタックし、そのため方程式は $\equiv$ によって成立しません。パスが必要です。
:::

::: solution exr:idty-assoc
動機 $C\,x\,y\,p = \Pi z{:}A.\,\mathrm{Id}_A(y, z) \to \mathrm{Id}_A(x, z)$ およびベース ケース $\lambda z\,q.\,q$ を使用して、$p$ で誘導を使用します。つまり$\mathrm{trans}'(\mathrm{refl}_y, q) \equiv q$。結合性については、$q : \mathrm{Id}_A(y, w)$ と $r : \mathrm{Id}_A(w, z)$ をモチーフにバインドして、$p$ で帰納法を再度使用します。これにより、すべての $w$、$z$、$q$、および $r$ に対して $\mathrm{trans}'(\mathrm{trans}'(p, q), r) = \mathrm{trans}'(p, \mathrm{trans}'(q, r))$ が示されます。 $p = \mathrm{refl}_y$ では、両側が $\mathrm{trans}'(q, r)$ になるため、$\lambda w\,z\,q\,r.\,\mathrm{refl}_{\mathrm{trans}'(q, r)}$ がそれを証明します。その証拠は、@thm:idty-groupoid の法則 4 のミラーです。
:::

::: solution exr:idty-ap-trans
基本ケース $p = \mathrm{refl}_x$ では、目標は $\mathrm{ap}_f(\mathrm{trans}(\mathrm{refl}_x, q)) = \mathrm{trans}(\mathrm{refl}_{f\,x}, \mathrm{ap}_f(q))$ です。 $\mathrm{trans}$ は 2 番目のパスでのみ計算するため、どちらの側も減少しません。そのため、$\mathrm{refl}$ は証明になりません。これを直すには、@thm:idty-groupoidの左単位則を$\lambda_q : \mathrm{trans}(\mathrm{refl}, q) = q$とします。次に、$\lambda_q$ 上の関数 $\mathrm{ap}_f$ の $\mathrm{ap}$ は、左側から $\mathrm{ap}_f(q)$ へのパスを与え、$\mathrm{sym}(\lambda_{\mathrm{ap}_f(q)})$ は右側に進みます。それらの合成は基本ケースを証明します。 @prop:idty-ap と同様に、$q$ での誘導により、この作業が回避されます。
:::

::: solution exr:idty-k-uip
$x$ のループ上のファミリー $C\,p = \mathrm{Id}(p, \mathrm{refl}_x)$ を考えてみましょう。そのケース $C\,\mathrm{refl}_x$ には $\mathrm{refl}_{\mathrm{refl}_x}$ があるため、K は $\Pi p.\,\mathrm{Id}(p, \mathrm{refl}_x)$ を与えます。 UIP の場合は、$p, q : \mathrm{Id}_A(x, y)$ とします。基点 $x$ と動機 $\lambda w\,q.\,\Pi p{:}\mathrm{Id}_A(x, w).\,\mathrm{Id}(p, q)$ による $q$ の帰納法に基づいて、$\Pi p{:}\mathrm{Id}_A(x, x).\,\mathrm{Id}(p, \mathrm{refl}_x)$ を証明するだけで十分であり、これが最初に証明された事実です。 K はその事実に対してのみ使用されます。
:::

::: solution exr:idty-contr-prop
$(c, h)$ を $\mathrm{isContr}(A)$ の項とし、各 $x$ に対して $h\,x : \mathrm{Id}(c, x)$ とします。 $x, y : A$ の場合、パス $\mathrm{trans}(\mathrm{sym}(h\,x), h\,y)$ は $x$ から $c$、さらに $y$ に進みます。したがって、$\lambda x\,y.\,\mathrm{trans}(\mathrm{sym}(h\,x), h\,y)$ は $\mathrm{isProp}(A)$ の用語です。
:::

::: solution exr:idty-groupoid-left
$\mathrm{trans}'(\mathrm{refl}, q) \equiv q$では、$\equiv$により左単位則が成り立ち、$\mathrm{refl}_q$により証明されます。正しい単位法則 $\mathrm{trans}'(p, \mathrm{refl}) = p$ は、$p$ で帰納する必要があります。$\mathrm{refl}$ では、両側が $\mathrm{refl}$ です。 $\mathrm{sym}$ と $\mathrm{trans}'$ はどちらも $\mathrm{refl}$ で計算されるため、逆の法則と $\mathrm{sym}(\mathrm{sym}(p)) = p$ は、@thm:idty-groupoid と同様に、$p$ で帰納法によって計算されます。結合性は@exr:idty-assocです。 $\mathrm{trans}(p, q) = \mathrm{trans}'(p, q)$ の場合、$q$ で誘導を使用し、次に $p$ で誘導を使用します。左側は $p$ になり、右側は $\mathrm{trans}'(p, \mathrm{refl})$ になります。これは、$p$ が $\mathrm{refl}$ になると、$\mathrm{refl}$ になります。したがって、最後の基本ケースでは両側が $\mathrm{refl}$ になります。
:::

::: solution exr:idty-loops
すべての家族に対して K を $x$ に保持します。ファミリ $C\,p = \mathrm{Id}(p, \mathrm{refl}_x)$ の場合、@exr:idty-k-uip のように、各ループから $\mathrm{refl}_x$ へのパスが与えられます。逆に、各ループを $u_p : \mathrm{Id}(\mathrm{refl}_x, p)$ とし、仮説の対称形式を $p$ とします。 $C$ および $c : C\,\mathrm{refl}_x$ の場合、$\mathrm{transport}^C(u_p, c)$ という用語のタイプは $C\,p$ であるため、K は $x$ に当てはまります。仮説がすべての点で成立する場合、基点 $x$ は任意であるため、@exr:idty-k-uip の後半は $A$ の UIP を与えます。
:::

::: solution exr:idty-bool-equivs-tt
同等のものは、$(f, b)$ と $b : \mathrm{biinv}(f)$ のペアです。まず、$f\,\mathrm{true}$と$f\,\mathrm{false}$は異なります。パス $\mathrm{Id}(f\,\mathrm{true}, f\,\mathrm{false})$ は、左逆 $g$ の $\mathrm{ap}_g$ と $b$ のパスにより、パス $\mathrm{Id}(\mathrm{true}, \mathrm{false})$ を与えます。 `true` から $\mathrm{Unit}$ および `false` から $\mathrm{Empty}$ に送信するファミリー内のトランスポートは、そのパスを $\mathrm{Empty}$ の期間に変換します。次に、$f\,\mathrm{true}$ と $f\,\mathrm{false}$ のケースでは 2 つのケースが残り、それぞれの $f$ は $\mathrm{id}$ または $\mathrm{not}$ と両方の点で一致します。 $\mathrm{Bool}$ の帰納法により、すべての点で一致し、関数拡張性によりパス $\mathrm{Id}(f, \mathrm{id})$ または $\mathrm{Id}(f, \mathrm{not})$ が得られます。ペア間のパスを取得するには、このパスに沿って $b$ を転送し、それを等価性または否定の 2 番目の要素と比較します。ここで、$\mathrm{biinv}(\mathrm{id})$ と $\mathrm{biinv}(\mathrm{not})$ が命題であるという事実がパスを示します。最後に、これら 2 つの等価性は異なります。なぜなら、それらの間のパスは $\mathrm{ap}$ によってパス $\mathrm{Id}(\mathrm{true}, \mathrm{false})$ を与えるためです。これは上記のように反駁されます。
:::

::: solution exr:idty-not-lean-general
無関係性の証明により、`ua e` と `rfl` は `α = α` の同じ証明となるため、`e` での仮説は、`e ≠ Equiv.refl α` に対して `Equiv.cast rfl = e`、つまり `Equiv.refl α = e` を示します。 Mathlib チェックを備えた Lean 4.36.0:

```lean
theorem not_univalence {α : Type} (e : α ≃ α) (he : e ≠ Equiv.refl α)
    (ua : (α ≃ α) → α = α) (h : ∀ e, Equiv.cast (ua e) = e) : False :=
  he (proof_irrel (ua e) rfl ▸ h e : Equiv.cast rfl = e).symm
```

@thm:idty-not-lean は `α = Bool` および `e = notEquiv` の場合で、`he` の場合は `refl_ne_not` です。
:::

::: solution exr:idty-groupoid-interpretation
閉じたタイプはグループイド $G$、閉じた項はオブジェクト、$\mathrm{Id}_G(a, b)$ は $a$ から $b$ へ、$\mathrm{refl}_a = 1_a$ までの矢印の離散グループイドです。 $x, y : G$ および $p : \mathrm{Id}(x, y)$ 上の動機 $C$ は、トリプル $(x, y, p)$ のグループイド上の関手であり、$c$ は、各 $x$ に対して $C(x, x, 1_x)$ のオブジェクト $c\,x$ を与えます。矢印 $p : a \to b$ の場合、$(1_a, p)$ のペアは $(a, a, 1_a)$ から $(a, b, p)$ への矢印であり、$\mathrm{J}_C(c, a, b, p)$ は $C(1_a, p)$ の下の $c\,a$ のイメージです。 $p = 1_a$ では、この矢印は恒等式であり、関手はそれを恒等式に送信するため、$\mathrm{J}_C(c, a, a, 1_a) = c\,a$: 計算ルールが成り立ちます。集合と全単射の世界では、2 つの要素を持つ集合の 2 つの全単射は、$\mathrm{Bool}$ からそれ自体への 2 本の矢印です。これらは $\mathrm{Id}(\mathrm{Bool}, \mathrm{Bool})$ の 2 つの要素であり、離散グループイドにはそれらの間に矢印がないため、UIP は失敗します。
:::

::: solution exr:idty-hott-paths
各経路は $p$ で帰納法によって証明され、$p = \mathrm{refl}_a$ では左側が @prop:idty-transport によって $q$ に縮小されます。まず、右辺 $\mathrm{trans}(q, \mathrm{refl}_a)$ は $q$ になり、$\mathrm{refl}_q$ がそれを証明します。 2 番目については、$\mathrm{sym}(\mathrm{refl}_a) \equiv \mathrm{refl}_a$ であるため、右側 $\mathrm{trans}(\mathrm{sym}(\mathrm{refl}_a), q)$ は $\mathrm{trans}(\mathrm{refl}_a, q)$ に減少し、この項がスタックし、@thm:idty-groupoid の左単位則がパスを与えます。 3 番目の場合、右側は $\mathrm{trans}(\mathrm{refl}_a, q)$ に減少し、左側の単位則が再び終了します。 HoTT 本では、同じ 3 つのパスを補題 2.11.2 で証明しており、その構成は図の順序で書かれています。
:::

::: solution exr:idty-compute-laws
`trans_refl` の証明は帰納ではなくパスの `Id.refl` であるため、そのチェックでは $\mathrm{trans}(p, \mathrm{refl})$ と $p$ が一度に比較され、最初のステップで `trans` が展開されます。他の証明は動機付きの `Id.rec.{1}` であり、基本ケースは基点と `Id.refl α x` に適用された動機と一致する必要があり、これには 2 つの β ステップが必要です。 `sym`の計算ルールのチェックが出力されます

```text
Π(α : Type). Π(x : α). Id (Id α x x) (Id.refl α x) (Id.refl α x) ≡ Π(α : Type). Π(x : α). Id (Id α x x) (sym α x x (Id.refl α x)) (Id.refl α x) by δ sym, β, β, β, β, ι Id.rec
```

その後に、用語とそのタイプを含む行 `⊢` が続きます。カーネルは `sym` を展開し、それに 4 つの引数を与え、`Id.rec` の 1 つの ι ステップによって `Id.refl α x` に縮小します。
:::

::: solution exr:idty-compute-whnf
3 つのコマンドは出力します。

```text
Id.refl Nat 2
δ transport, β, β, β, β, β, β, ι Id.rec
Id.refl Nat 1
δ trans, β, β, β, β, β, β, ι Id.rec
Id.refl Bool ((λ(n : Nat). Bool.true) 3)
δ ap, β, β, β, β, β, β, ι Id.rec
```

それぞれが 1 つの δ ステップ、6 つの引数に対して 6 つの β ステップ、および 1 つの ι ステップを実行し、合計 8 つのステップを実行します。最後の結果は、ヘッドがコンストラクター `Id.refl` であるため、弱いヘッド正規形になります。リダクションは先頭で停止し、引数 `(λ(n : Nat). Bool.true) 3` ($\mathrm{Bool.true}$) をもう 1 β ステップだけリダクションしません。
:::

::: solution exr:idty-lean-transport
Mathlib チェックを備えた Lean 4.36.0:

```lean
universe u v

def transport {α : Sort u} (P : α → Sort v) {a b : α} (h : a = b) (u : P a) : P b :=
  Eq.rec (motive := fun x _ => P x) u h

example {α : Sort u} (P : α → Sort v) (a : α) (u : P a) : transport P rfl u = u := rfl

theorem transport_trans {α : Sort u} (P : α → Sort v) {a b c : α} (h : a = b) (k : b = c)
    (u : P a) : transport P (h.trans k) u = transport P k (transport P h u) := by
  cases h; cases k; rfl

example {α : Sort u} (P : α → Sort v) {a b : α} (h : a = b) (u : P a) :
    transport P h u = h ▸ u := rfl
```

最初の `rfl` は、`Eq.rec` の ι ルールです。 2 番目の法則では、`cases` は `h` でパス誘導を実行し、次に `k` でパス誘導を実行し、両方のステップの後、両側は `u` になります。
:::

::: solution exr:idty-lean-bool
Mathlib チェックを備えた Lean 4.36.0、セクション 11.7 の `notEquiv` および `bool_equivs`:

```lean
theorem trans_self (e : Bool ≃ Bool) : e.trans e = Equiv.refl Bool := by
  rcases bool_equivs e with rfl | rfl <;> exact Equiv.ext fun b => by cases b <;> rfl
```

したがって、2 つの等価性のそれぞれはそれ自身の逆元であり、`Bool` の等価性のグループは 2 つの要素を持つグループです。ホモトピー型理論では、一価性により、ループ $\mathrm{trans}(\mathrm{ua}(\mathrm{not}), \mathrm{ua}(\mathrm{not})) = \mathrm{refl}$ にも同じことが当てはまります。そのため、@fig:idty-bool のループ $\mathrm{ua}(\mathrm{not})$ は自明なループまで 2 周します。
:::
