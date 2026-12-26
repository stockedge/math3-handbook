---
title: 「UIPと公理K」
---

セクション 11.1 では、1 つの方程式の 2 つの証明が等しいかどうかを尋ねました。 Martin-Löf のアイデンティティ タイプの場合、質問には 2 つの標準形式があります。

::: definition def:idty-uip (UIPと公理K)
**タイプ $A$ の ID 証明の一意性** は次のステートメントです。
$$ \Pi x\,y{:}A.\,\Pi p\,q{:}\mathrm{Id}_A(x, y).\,\mathrm{Id}_{\mathrm{Id}_A(x, y)}(p, q). $$
$A$ の **公理 K** は、各 $x : A$ および各ファミリー $C : \mathrm{Id}_A(x, x) \to \mathrm{Type}$ について、
$$ C\,\mathrm{refl}_x \to \Pi p{:}\mathrm{Id}_A(x, x).\,C\,p. $$
:::

::: lean def:idty-uip
:::

Streicher による公理 K は、ループの帰納原理です。$x$ で各ループのプロパティを証明するには、$\mathrm{refl}_x$ について証明するだけで十分です。これは、@fig:idty-j が言った、K の動機が両方の終点を固定するため、J は与えないというルールです。 UIP では、$A$ の ID タイプにはパスまでの要素が最大 1 つあると言われています。

::: theorem thm:idty-k-uip (K と UIP は同等です)
各タイプ $A$ について、$A$ の公理 K は、$A$ の UIP が成立する場合にのみ成立します。
:::

::: proof
Kに持たせてください。 $x$ を修正し、基点 $x$ を使用した $q$ 上のパス帰納法に基づいて、$y$ および $q : \mathrm{Id}_A(x, y)$ ごとに $\Pi p{:}\mathrm{Id}_A(x, y).\,\mathrm{Id}(p, q)$ を証明します。ベースケースは$\Pi p{:}\mathrm{Id}_A(x, x).\,\mathrm{Id}(p, \mathrm{refl}_x)$です。これは、$C\,p = \mathrm{Id}(p, \mathrm{refl}_x)$ ファミリの K であり、そのケース $C\,\mathrm{refl}_x$ には $\mathrm{refl}_{\mathrm{refl}_x}$ という用語があります。

UIP を保持し、$C$、$c : C\,\mathrm{refl}_x$、$p : \mathrm{Id}_A(x, x)$ を与えます。 UIP ではパス $u : \mathrm{Id}(\mathrm{refl}_x, p)$ が与えられ、$\mathrm{transport}^C(u, c)$ は $C\,p$ の用語です。 ∎
:::

::: lean thm:idty-k-uip
:::

前半の証明では、$q$ で経路誘導を使用し、ループ $p$ を固定し、J が実行できない作業を K が実行します。ヘドバーグは、公理を追加しない恒等型の規則 [@hedberg1998] によって、等価性が決定可能な型が UIP を満たすことを証明しました。したがって、`Nat` と `Bool` は公理なしで UIP を満たします。質問は他の型、特に型の世界についてです。

カーネルは障害物を示しています。動機 $\lambda z\,q.\,\mathrm{Id}(q, \mathrm{refl}_x)$ を使用して、ベースのパス帰納法によってループの UIP を証明してみます。この動機では、$z$ が変数の場合、$q : \mathrm{Id}_A(x, z)$ と $\mathrm{refl}_x : \mathrm{Id}_A(x, x)$ の型が異なるため、動機は適切に型指定されません。コマンド `idty -laws` は、カーネルの応答で終了します。

```text
UIP by based path induction refused: in Id.rec.{1} α x (λ(z : α). λ(q : Id α x z). Id (Id α x z) q (Id.refl α x)): in Id (Id α x z) q (Id.refl α x): Id α x x ≢ Id α x z
```

失敗した証明は失敗の証明ではありません。 Hofmann と Streicher はモデル [@hofmann1998] を与えました。型理論のモデルは、各型を数学的オブジェクトとして、各項をその要素として解釈し、各ルールが成り立つようにします。モデル内で失敗したステートメントには、ルールによる証明がありません。彼らの **グループイド モデル** は、型をグループイドとして、用語をそのオブジェクトとして、そして $\mathrm{Id}_A(a, b)$ を $a$ から $b$ への矢印のセットとして解釈します。

::: theorem thm:idty-hofmann-streicher (The groupoid model, after Hofmann and Streicher) {lean="none: the groupoid model of type theory is not defined in Lean"}
Π 型、Σ 型、恒等型および宇宙を備えた内包的 Martin-Löf 型理論には、各閉じた型がグループイドであり、各閉じた項 $a : A$ がそのオブジェクトであるモデルがあります。 $\mathrm{Id}_A(a, b)$ の要素は、$a$ から $b$ への矢印であり、$\mathrm{refl}_a$ は恒等矢印であり、J はグループイド構造によって定義されます。このモデルでは、ユニバースは集合と全単射のグループイドであるとみなすことができるため、$\mathrm{Id}(\mathrm{Bool}, \mathrm{Bool})$ には 2 つの異なる要素があります。したがって、UIP と公理 K は、ルール [@hofmann1998] から証明できません。
:::

J の解釈では、グループイドが重要になります。コンテキスト $\Gamma$ に依存するタイプは、$\Gamma$ の groupoid から groupoid への関手であるため、コンテキストの各矢印がファイバーを移動します。 ID タイプ $\mathrm{Id}_A(x, y)$ は、$(x, y)$ ペア上の $x$ から $y$ までの矢印のセットのファミリーです。この族は $x$ では反変であり、グループイドの逆関数により関手に変わります。矢印 $p : a \to b$ の場合、$1_a$ と $p$ のペアはトリプルのグループイド内の $(a, a, 1_a)$ から $(a, b, p)$ への矢印であり、$\mathrm{J}_C(c, a, b, p)$ はこの矢印の下の $c\,a$ のイメージです。 @fig:idty-groupoid-model は、タイプ `Bool` とその 2 つのループを持つモデルの世界を描画します。

::: figure fig:idty-groupoid-model {fig=f7-idty-groupoid-model width=1.0}
グループイド モデル内の宇宙、オブジェクト $\mathrm{Bool}$ の近く。グループイドにはオブジェクトとしてのセットと矢印としての全単射があります。 $\mathrm{Bool}$ には 2 つのループ (2 つの要素の同一性と交換) があるため、$\mathrm{Id}(\mathrm{Bool}, \mathrm{Bool})$ には 2 つの要素があります。グループの表が示すように、それ自体と構成されたスワップがアイデンティティです。
:::

このモデルは、$\mathrm{Id}_A(a, b)$ の各証明を $a \equiv b$ という判断に変える Martin-Löf の拡張規則にも反論します。このルールは UIP を暗黙的に示し、型チェックを決定不可能にします。内包型理論では UIP は未解決のままであり、2 つの考えられる答えから 2 つの理論が得られます。オプション `--without-K` が指定されていない限り、Agda がパターン マッチングでデフォルトで行うように、UIP または K を追加します。もう 1 つは、この章の最後のセクションで行うように、パスを真剣に受け止め、パスに情報を伝達させます。

Leanは、証明の無関係性の法則に従って最初の道を選びます。

::: proposition prop:idty-lean-uip (リーンのUIP)
Leanでは、任意の 2 つの証明 `p q : a = b` は、`proof_irrel p q` によっても、`rfl` によっても等しいです。公理 K は定義上成り立ちます。`C : a = a → Sort v`、`c : C rfl`、および `p : a = a` の場合、`c` という用語自体は `C p` 型になります。
:::

::: proof
`Eq` は `Prop` 内に存在し、`proof_irrel : ∀ {a : Prop} (h₁ h₂ : a), h₁ = h₂` は定義上の証明の無関係性の法則に従うLeanの定理です。つまり、1 つの命題の 2 つの項は定義上等しいです。したがって、`p ≡ q`、`rfl : p = p` のタイプは `p = q` になります。 K の場合、`p ≡ rfl` なので、`C p ≡ C rfl`、`c : C rfl` は変換により `C p` 型になります。 ∎
:::

::: lean prop:idty-lean-uip
:::

Lean 4.36.0 では両方の条件が受け入れられます。また、`c : P a` および `h : a = a` ごとに `@Eq.rec α a (fun x _ => P x) c a h = c` による `rfl` も受け入れます。これは、そのような各 `h` を `Eq.refl a` として扱うカーネルの縮小です。セクション 11.7 の @fig:idty-lean は、`Eq` がどこに配置されるかを示しています。

::: check chk:idty-uip
1. K が UIP を暗黙的に示す証明に基底パス帰納の動機を書きます。
2. グループイド モデルでは、集合と全単射の世界を持つ $\mathrm{Id}(\mathrm{Fin}\,3, \mathrm{Fin}\,3)$ にはいくつの要素がありますか?
:::
