---
title: 「スペースとしての型」
---

セクション 11.3 のグループイドの法則はパスに適用され、パス間のパスには 1 レベル上の独自の法則があります。タイプをスペース、タームをポイント、パスをパスとして読み取ります。その場合、@fig:idty-opening のように、パス間のパスはホモトピーとなり、レベルは際限なく続きます。この解釈では、タイプは ∞-groupoid であり、セクション 11.4 の groupoid モデルは最初のレベルのみを保持します。読み取りでは、パスが情報の伝達を停止するレベルによってタイプが並べ替えられます。

::: definition def:idty-contractible (短縮可能な型、命題、およびセット)
タイプ $A$ は、期間が次の場合、**収縮可能なタイプ**です。
$$ \mathrm{isContr}(A) = \Sigma c{:}A.\,\Pi x{:}A.\,\mathrm{Id}_A(c, x). $$
項が $\mathrm{isProp}(A) = \Pi x\,y{:}A.\,\mathrm{Id}_A(x, y)$ の場合は命題であり、項が $\mathrm{isSet}(A) = \Pi x\,y{:}A.\,\mathrm{isProp}(\mathrm{Id}_A(x, y))$ の場合は集合です。
:::

::: lean def:idty-contractible
:::

収縮タイプはパスまでの 1 点があり、中心 $c$ と各点へのパスがあります。命題はパスまでに最大 1 つの点を持ちます。そのため、点を持つ命題は縮約可能です。集合は、その恒等型が命題である型です。したがって、$\mathrm{isSet}(A)$ は、@def:idty-uip の形式の $A$ の UIP です。これらは最初の 3 つの h レベルです。各 ID タイプ $\mathrm{Id}_A(x, y)$ のレベルが $n$ であるとき、$A$ のレベルは $n + 1$ であり、縮小可能なタイプのレベルは 0 です。 @fig:idty-hlevels は 3 つのレベルを描画します。ヘドバーグの定理によれば、`Nat` と `Bool` は集合ですが、グループイド モデルの宇宙は集合ではありません。

::: figure fig:idty-hlevels {fig=f7-idty-hlevels width=1.0}
最初の 3 つの h レベル。収縮可能なタイプは、1 つのポイントと各ポイントへのパスです。空の型や単一点などの命題は、点を持つとすぐに縮約可能です。セットには多数の点が含まれる場合があり、2 点間にはホモトピーに至るパスが 1 つしかありません。グループイド モデルのユニバースなど、3 つのレベルの外側にあるタイプには、ある時点で 2 つの異なるループがあります。
:::

ホモトピーまでの逆関数を持つ空間間の関数は等価です。型理論では、逆関数にはそのパスが付属する必要があり、このデータの形式が重要です。

::: definition def:idty-equivalence (双方向可逆マップと等価性)
関数 $f : A \to B$ は、次の項を持つ場合、**双反転マップ**です。
$$ \mathrm{biinv}(f) = (\Sigma g{:}B \to A.\,\Pi x{:}A.\,\mathrm{Id}(g\,(f\,x), x)) \times (\Sigma h{:}B \to A.\,\Pi y{:}B.\,\mathrm{Id}(f\,(h\,y), y)). $$
等価性のタイプは $A \simeq B = \Sigma f{:}A \to B.\,\mathrm{biinv}(f)$ です。
:::

::: lean def:idty-equivalence
:::

この定義では、左の逆 $g$ と右の逆 $h$ が要求されますが、これらは異なる場合があります。次に、各 $y$ のパスによる $g\,y = g\,(f\,(h\,y)) = h\,y$ なので、それぞれがパスまでの両側逆になります。両方のパスの 1 つの逆関数は同じ等価性を与えますが、その型は一般に命題ではありません。関数拡張性を使用すると、型 $\mathrm{biinv}(f)$ は命題であるため、等価性はプロパティを備えた $f$ であり、追加の構造体 [@hottbook2013, Chapter 4] はありません。 $A$ の ID は、$g = h = \mathrm{id}$ とパス $\mathrm{refl}$ と同等です。

Lean は、フィールド `toFun`、`invFun`、`left_inv`、および `right_inv` を持つ、Mathlib の構造 `Equiv` としてこの概念を持ち、`α ≃ β` と書かれています。つまり、両方の方程式の 1 つの逆数です。 `Prop` では方程式が証明であるため、形式の選択は問題になりません。

## 一価公理

2 つの型間のパスにより等価性が得られます。 $\mathrm{Type}$ を宇宙とします。 $A, B : \mathrm{Type}$ の場合、次のように定義します。
$$ \mathrm{idtoeqv} : \mathrm{Id}_{\mathrm{Type}}(A, B) \to A \simeq B $$
パス誘導により、$\mathrm{refl}_A$ で $A$ の同一性が得られます。パスまでの、$p$ の最初のコンポーネントは $\mathrm{transport}^{\lambda X.\,X}(p, \cdot)$ であり、`cast` がLeanに含まれる関数です。

::: definition def:idty-univalence (一価公理)
ユニバース $\mathrm{Type}$ の **一価公理** は、$\mathrm{idtoeqv}$ がすべての $A, B : \mathrm{Type}$ にとって等価であると述べています。その逆は $\mathrm{ua} : A \simeq B \to \mathrm{Id}_{\mathrm{Type}}(A, B)$ と書きます。
:::

::: lean def:idty-univalence
:::

したがって、一価性状態は $\mathrm{Id}_{\mathrm{Type}}(A, B) \simeq (A \simeq B)$: 型間のパスは等価性と同じです。 @fig:idty-univalence は 2 つのマップを描画します。 Voevodsky は公理を提案し、それを使って等価な構造は等価であり、すべての構造が等価性を尊重するという型理論を提案しました。

::: figure fig:idty-univalence {fig=f7-idty-univalence width=1.0}
一価公理。左側はユニバース内の $A$ から $B$ へのパスのタイプ、右側は等価性のタイプです。マップ $\mathrm{idtoeqv}$ は右に進み、$\mathrm{refl}_A$ をアイデンティティに送信します。マップ$\mathrm{ua}$は左に進みます。 2 つの複合体はパスまでのアイデンティティです。点は $A = B = \mathrm{Bool}$ の場合を示しており、各辺には 2 つの項があります。
:::

Univalence は、セクション 11.5 の関数拡張性の問題を決定します。

::: theorem thm:idty-ua-funext (Univalence implies function extensionality) {lean="none: univalence is false in Lean, so the statement in Lean is empty"}
Π 型、Σ 型、恒等型、および一価公理を満たす宇宙 $\mathrm{Type}$ を含む Martin-Löf 型理論では、関数拡張性がすべての関数 $f, g : \Pi x{:}A.\,B\,x$ と $A : \mathrm{Type}$ および $B : A \to \mathrm{Type}$ に当てはまります。証明は Voevodsky [@hottbook2013, Section 4.9] によるものです。
:::

Awodey と Warren は、ルールのホモトピー解釈を提供しました。彼らはモデル カテゴリで ID タイプを解釈しました。ここで、パスは、ホモトピー理論 [@awodey2009] の意味でのパス オブジェクトです。一価公理はルールと一致します。 Voevodsky は、Kapulkin と Lumsdaine [@kapulkin2021] によって書かれた、一価の宇宙を持つ Kan 単純集合のモデルを構築しました。その証明には、アクセスできない基数を使用した古典的な集合論が使用されます。 Cohen、Coquand、Huber、Mörtberg は、構成的メタ理論 [@cohen2018] の立方体集合のモデルを使用した立方体型理論を与えました。その中で、関数拡張性と一価性は定理であり、パスは区間からの関数です。 **ホモトピー型理論**は、一価性を備えた Martin-Löf の型理論、およびその後のより高い帰納型を備えた型理論の研究であり、このセクション [@hottbook2013] のようにホモトピーによって読み取られます。

## 有限型の等価性

有限型の場合、等価性をリストできます。パッケージ `examples/F7/idty` はそれらをカウントします。

::: algorithm alg:idty-equivs (小さな有限型の等価性)
入力: サイズ $n$ および $m$。出力: 双反転マップ $\mathrm{Fin}\,n \to \mathrm{Fin}\,m$ とその数、およびすべてのマップの数。

1. $m^n$ マップ $\mathrm{Fin}\,n \to \mathrm{Fin}\,m$ を値のリストとしてリストします。
2. 各マップ $f$ について、$n^m$ マップ $g : \mathrm{Fin}\,m \to \mathrm{Fin}\,n$ を検索して、各 $i$ について $g\,(f\,i) = i$ を使用して左逆を検索し、各 $j$ について $f\,(g\,j) = j$ を使用して右逆を検索します。
3. 両方ある場合は、$f$ を保持します。
:::

::: lean alg:idty-equivs
:::

`Example_equivs` の例では、`false` を 0、`true` を 1 として 4 つのマップ $\mathrm{Bool} \to \mathrm{Bool}$ を出力し、その後、$n, m \le 3$ のカウント $k/M$ を出力します。

```text
const false [0 0] left inverse false right inverse false
id          [0 1] left inverse true right inverse true
not         [1 0] left inverse true right inverse true
const true  [1 1] left inverse false right inverse false
n = 0: 1/1 0/1 0/1 0/1
n = 1: 0/0 1/1 0/2 0/3
n = 2: 0/0 0/1 2/4 0/9
n = 3: 0/0 0/1 0/8 6/27
```

テスト `TestEquivCounts` は最大 4 までチェックするため、カウントは対角線上では $n!$、対角線上では 0 になります。 したがって、$\mathrm{Bool} \simeq \mathrm{Bool}$ には 2 つの要素があり、グループイド モデルと同様に、一価性により $\mathrm{Id}(\mathrm{Bool}, \mathrm{Bool})$ にはパスまでの 2 つの要素があります。セクション 11.7 は、これをLeanが一価性を否定する証拠に変えます。

::: check chk:idty-homotopy
1. $\mathrm{Unit}$ を収縮可能にする中心とパスを与えてください。
2. $\mathrm{idtoeqv}(\mathrm{refl}_{\mathrm{Bool}})$ は `true` を何に送信しますか?
:::
