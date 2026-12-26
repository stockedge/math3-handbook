---
title: 「予測不可能な小道具」
---

@prop:univ-imax-prop によって、`Prop` への Π 型は、その領域が何であれ命題です。したがって、`Prop` は、ユニバース上の数量詞が 1 レベル上に移動するというタワーのルールを破ります。このセクションでは、ルールを述べ、それが何を与えるのか、そしてその代償を示します。ほとんどの命題は分解してデータを与えることはできません。

## 独自の量化子を保持するユニバース

ユニバース $U$ は、すべてのユニバースのすべてのタイプ $A$ について、$x : A$ の下で $B : U$ であるときは常に $\Pi x{:}A.\,B : U$ の場合、**予測不可能なユニバース**です。構法の微積分のソート $*$ は、ルール $(\square, *)$ (@def:dept-coc) によって暗示的であり、Leanでは `Prop` がその代わりになります。

::: proposition prop:univ-prop-impredicative (プロップは予測不可能です)
$\Gamma \vdash A : \mathrm{Sort}\,u$ と $\Gamma, x : A \vdash B : \mathrm{Prop}$ の場合は、各レベル $u$ で $\Gamma \vdash \Pi x{:}A.\,B : \mathrm{Prop}$ になります。特に `∀ p : Prop, p → p` は命題であり、
```lean
def PAnd (a b : Prop) : Prop := ∀ c : Prop, (a → b → c) → c
```
すべての命題 `a` および `b` に対して `PAnd a b ↔ a ∧ b` を使用します。
:::

::: proof
@def:univ-imax では、Π 型は `Sort (imax u 0)`、$\mathrm{imax}\,u\,0 = 0$ に存在するため、`Prop` に存在します。 `PAnd`の本体は命題に`c : Prop`を超えたΠ型なので、`Prop : Type`ですが命題です。等価性については、`PAnd a b` の `h` を証明すると、`h (a ∧ b) And.intro : a ∧ b` が得られます。逆に、`x : a` と `y : b` から、用語 `fun c k => k x y` は `PAnd a b` を証明します。
:::

::: lean prop:univ-prop-impredicative
:::

@fig:univ-prop は 2 種類の量化子を並べて設定します。

::: figure fig:univ-prop {fig=f7-univ-prop width=1.0}
Π型が着地する場所。左側では、`∀ α : Type, α → α` が `Type` を上回り、タワーの上に矢印で描かれた 1 レベル上の `Type 1` に到達します。右側では、`∀ α : Type, Nonempty α → Nonempty α` は `Type` から変数を取得して `Prop` に到達します (下矢印)。`∀ p : Prop, p → p` は `Prop` から変数を取得してそこに留まり、ループになります。
:::

## ゲイン

第 5 章のエンコーディングは `Prop` 内で動作します。 @prop:sysf-connectives と $A \wedge B = \forall X.\,(A \to B \to X) \to X$ および $\bot = \forall X.\,X$ の接続詞は、同じ証明でLeanの命題 `PAnd a b` および `∀ c : Prop, c` になります。システム F は立方体のシステム λ2 であり、λ2 は構築微積分の内部に位置するため、システム F の各タイプは `Prop` の命題になります。

このルールにより、ステートメントがすべてのステートメントを定量化することもできます。排中律 `∀ p : Prop, p ∨ ¬p` は命題であるため、他のものと同様に公理または仮説になる可能性があります。

## 費用

レイノルズは、システム F の型には、各型がそのすべての値のセットであるモデルがないことを示しました (@thm:sysf-reynolds)。 `Prop` の場合、Leanは問題を回避します。証明には情報が含まれず、モデルは各命題を最大 1 つの要素からなるセットとして読み取ることができます。このような集合の積には要素が 1 つしかないため、そこでは予測規則は無害になります。この解釈では、1 つのことを禁止しています。それは、命題の証明をデータに送信し、2 つの証明を区別する関数です。

帰納型のリカーサーは、その項を動機に送信します。 `Prop` の型の場合、$u \ge 1$ を含む `Sort u` への動機はプルーフをデータに送信します。 `Prop` 以外の宇宙への帰納的命題の消去は **大規模消去** です。 Lean では、@sec:univ-irrelevance の命題に対してのみ許可されます。他の場合、リカーサーの動機は `Prop` に到達する必要があります。Lean が出力する `@Or.rec` のタイプは `∀ {a b : Prop} {motive : a ∨ b → Prop}` で始まります。

::: theorem thm:univ-no-large-or (Or の大規模な除外はありません)
あらゆる種類の動機と 2 つの ι ルールを備えた `Or` のリカーサーを Lean に追加します。次に、`Bool` の `true ≡ false` と、すべての型に用語があります。
:::

::: proof
`f : True ∨ True → Bool` を、動機 `fun _ => Bool` とケース `fun _ => true` および `fun _ => false` を持つリカーサーとします。 ι ルールによると、`f (Or.inl trivial) ≡ true` および `f (Or.inr trivial) ≡ false`。 2 つの証明 `Or.inl trivial` と `Or.inr trivial` は同じタイプ、つまり命題を持っているため、証明の無関連性 (@sec:univ-irrelevance) により定義的には同等です。つまり`true ≡ f (Or.inl trivial) ≡ f (Or.inr trivial) ≡ false`。次に、`rfl : true = false`、および動機 `fun _ => Prop` を持つ関数 `Bool.rec False True : Bool → Prop` は、`true` を `True` に送信し、`false` を `False` に送信するため、`True` の証明が `False` の証明に変わります。 `False` から `False.rec` はあらゆるタイプの項を与えます。
:::

::: lean thm:univ-no-large-or
:::

この証明では、証明の無関連性と 2 つの異なる閉じられた証明のみが使用されます。命題証明の無関連性(@prop:typ-proof-irrelevance)だけでは、`congrArg f`により`true = false`が得られ、結論は同じです。第 8 章では、`Or` から `Type` (@exr:indt-paulinmohring1993) について同じ議論が行われました。したがって、Leanは、証明が無関係であるか、2 つのコンストラクターを含む命題が `Type` に消去される可能性があるかのどちらかを選択する必要があります。それは無関係なままです。

::: check chk:univ-prop
1. `∀ α : Type 3, Nonempty α` はどの宇宙にありますか?
2. `PAnd` のスタイルで、含意命題として `∃ x, p x` を書きます。
:::
