---
title: 「カーネル内の商」
---

F4 の商型 (@def:sfq-quotient-type) は、Leanでは帰納型ではありません。これらは、カーネルが 1 つの宣言 (`quotDecl`) と、カーネルが名前で認識している 1 つの計算ルールで追加する 4 つの定数です。公理 `Quot.sound` はこれらに付属しており、F4 (@prop:sfq-funext-from-quot) の機能拡張性の証明も付属しています。

## 4 つの定数

::: definition def:lkern-quot (リーンの商定数)
タイプ $A : \mathrm{Sort}\,u$ とリレーション $r : A \to A \to \mathrm{Prop}$ の場合、宣言 `quotDecl` により 4 つの定数が追加されます。

$$ \begin{aligned} \mathrm{Quot}\,r &: \mathrm{Sort}\,u,\\ \mathrm{Quot.mk}\,r &: A \to \mathrm{Quot}\,r,\\ \mathrm{Quot.lift} &: (f : A \to B) \to (\forall a\,b,\ r\,a\,b \to f\,a = f\,b) \to \mathrm{Quot}\,r \to B,\\ \mathrm{Quot.ind} &: (\forall a,\ P\,(\mathrm{Quot.mk}\,r\,a)) \to \forall q : \mathrm{Quot}\,r,\ P\,q, \end{aligned} $$

暗黙の引数として $A$、$r$、$B : \mathrm{Sort}\,v$、および $P : \mathrm{Quot}\,r \to \mathrm{Prop}$ を使用します。それらの計算ルールは ι ステップです

$$
\mathrm{Quot.lift}\,f\,h\,(\mathrm{Quot.mk}\,r\,a) \to f\,a, \qquad \mathrm{Quot.ind}\,h\,(\mathrm{Quot.mk}\,r\,a) \to h\,a 。
$$ {#eq:lkern-quot-iota}

公理 `Quot.sound` の型は $r\,a\,b \to \mathrm{Quot.mk}\,r\,a = \mathrm{Quot.mk}\,r\,b$ です。
:::

::: lean def:lkern-quot
:::

`Quot.lift` の型には `Eq` が記載されているため、カーネルは 4 つの定数を追加する前に、環境に `Eq` と 1 つのコンストラクター `Eq.refl` があることを確認します。ルール @eq:lkern-quot-iota は `whnf_core` (@def:lkern-whnf、ステップ 3、および @fig:lkern-quot) にあります。 `Quot.lift` の 6 番目の引数、または `Quot.ind` の 5 番目の引数が弱い頭部正規形 `Quot.mk r a` を持つ場合、カーネルは関数を `a` に適用します。

::: figure fig:lkern-quot {fig=f7-lkern-quot width=1.0}
Lean における商の 4 つの定数。 `Quot` と `Quot.mk` は型とその要素を構築します。 `Quot.lift` および `Quot.ind` は、$A$ 上の関数または証明を `Quot r` 上の関数または証明に変換します。 `Quot.lift` の ι ステップは下部の矢印です。陰影を付けた公理 `Quot.sound` が、図内の唯一の公理です。
:::

`Quot.ind` のルールは証明を構築しますが、いずれにしても証明は @prop:lkern-proof-irrelevance によって等しいため、`Quot.lift` のルールのみがカーネルが証明できる内容を変更します。公理 `Quot.sound` にはルールがないため、その証明の 1 つに沿ったキャストは停止します。 `Nat` で $r\,a\,b := \mathrm{True}$ を取得し、`Quot.sound trivial` で `e01 : Quot.mk r 0 = Quot.mk r 1` を取得します。定数動機 `Nat` を持つ閉じた項 `Eq.rec 5 e01` はリテラルに還元されず、Leanは 5 を伴う方程式の `rfl` を拒否します。

## なぜ公理が健全なのか

以下の定理は、私たちが述べるだけですが、公理 `Quot.sound` が安全である理由です。

::: theorem thm:lkern-quot-sound (Soundness of Quot.sound) {lean="none: the set model of Lean is not defined in Lean"}
カルネイロの論文 [@carneiro2019] のLean 3 のモデルのように、各タイプをセットとして解釈します。 $\mathrm{Quot}\,r$ を $r$ を含む最小同値関係のクラスのセットとし、$\mathrm{Quot.mk}\,r\,a$ を $a$ のクラスとし、$\mathrm{Quot.lift}\,f\,h$ を $a$ のクラスを $f\,a$ に送信します。次に、@def:lkern-quot の 4 つの定数にはそれぞれの型があり、ルール @eq:lkern-quot-iota は方程式として保持され、`Quot.sound` は true になります。したがって、このモデルでそれなしのLeanが一貫している場合は、`Quot.sound` を使用したLeanも一貫しています。
:::

各部分はセットに関する事実です。 `Quot.lift f h` は、$h$ が $f$ が関連要素に等しい値を取ることを示しているため、$r$ を含む最小等価関係のクラスも同様に定義されています。各クラスはある $a$ のクラスであるため、`Quot.ind` が成り立ちます。関連する要素が同じクラスを持つため、`Quot.sound` が成り立ちます。カルネイロは、モデル [@carneiro2019, Chapter 6] 全体で完全な証拠を示しています。

## 機能拡張性の追跡

Leanでは、関数拡張性 (@def:sfq-funext) は定理 `funext` であり、次の用語によってファイル `Init/Prelude.lean` で証明されています。

```lean
theorem funext {α : Sort u} {β : α → Sort v} {f g : (x : α) → β x}
    (h : ∀ x, Eq (f x) (g x)) : Eq f g :=
  let eqv (f g : (x : α) → β x) := ∀ x, Eq (f x) (g x)
  let extfunApp (f : Quot eqv) (x : α) : β x :=
    Quot.liftOn f
      (fun (f : ∀ (x : α), β x) => f x)
      (fun _ _ h => h x)
  congrArg extfunApp (Quot.sound h)
```

::: theorem thm:lkern-funext (商からの関数拡張性)
関数 $f, g : \Pi x{:}A.\,B\,x$ の場合、$\forall x,\ f\,x = g\,x$ の証明により、公理 `Quot.sound` を使用し、他の公理を使用しない $f = g$ の証明が得られます。上記の用語はそのような証拠であり、Leanのカーネルはそれを受け入れます。
:::

::: proof
$\Pi x{:}A.\,B\,x$ タイプのリレーションを $E\,f\,g := \forall x,\ f\,x = g\,x$ とし、$\mathrm{Quot}\,E \to \Pi x{:}A.\,B\,x$ タイプの $e := \lambda q\,x.\,\mathrm{Quot.lift}\,(\lambda k.\,k\,x)\,(\lambda k\,k'\,p.\,p\,x)\,q$ とします。 `Quot.lift` の 2 番目の引数は正しい型です。$p : E\,k\,k'$ の場合、項 $p\,x$ は $k\,x = k'\,x$ を証明します。 $h : E\,f\,g$ なので、公理は $\mathrm{Quot.sound}\,h : \mathrm{Quot.mk}\,E\,f = \mathrm{Quot.mk}\,E\,g$ を与え、それに適用される `congrArg e` の型は次のようになります。

$$
e\,(\mathrm{Quot.mk}\,E\,f) = e\,(\mathrm{Quot.mk}\,E\,g)。
$$ {#eq:lkern-funext-type}

カーネルは、この型が定義上 $f = g$ と等しいことを示す必要があります。 2 つの `let` は、カーネルが本体の型 (@def:lkern-whnf) を推論するときに ζ ステップで削除され、`Quot.liftOn q f h` は `Quot.lift f h q` までδ ステップで展開される定義です。 @eq:lkern-funext-type と $f = g$ の両側には先頭 `Eq` があるため、カーネルは引数を比較します (@def:lkern-defeq、ステップ 7)。左側では、カーネルは $e\,(\mathrm{Quot.mk}\,E\,f)$ を自由変数 $f$ と比較します。

1. β ステップは $\lambda x.\,\mathrm{Quot.lift}\,(\lambda k.\,k\,x)\,(\ldots)\,(\mathrm{Quot.mk}\,E\,f)$ (λ 項) を与えますが、$f$ は変数です。
2. 関数の η (ステップ 8) は、新しい変数 $x$ について本体を $f\,x$ と比較します。
3. `Quot.lift` の ι ステップ @eq:lkern-quot-iota は $(\lambda k.\,k\,x)\,f$ を与えます。
4. β ステップでは、右辺である $f\,x$ が得られます。

同じ 4 つのステップで $e\,(\mathrm{Quot.mk}\,E\,g) \equiv g$ が表示されます。この項の定数は `Quot`、`Quot.mk`、`Quot.lift`、`Quot.liftOn`、`congrArg`、`Eq`、`Quot.sound` で、最後のものだけが公理なので、`#print axioms funext` は `[Quot.sound]` になります。
:::

::: lean thm:lkern-funext
:::

ステップ 3 の ι ステップは、F4 が @thm:sfq-lift (@exr:lkern-funext-proof) のルールで実行した作業を実行します。

::: check chk:lkern-quotients
1. カーネルが 2 つの証明が等しいかどうかを判断するために `Quot.ind` のルールが必要ないのはなぜですか?
2. @thm:lkern-funext の証明のどの段階で公理 `Quot.sound` が使用され、どの段階で `Quot.lift` の規則が使用されますか?
:::
