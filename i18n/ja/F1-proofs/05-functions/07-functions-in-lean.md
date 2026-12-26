---
title: リーンの機能
---

このセクションでは、証明アシスタント Lean とそのライブラリ Mathlib がこの章のアイデアをどのように記述するかを示します。これを読むために Lean を実行する必要はありません。各リストは短く、テキストで各行が説明されています。第 12 章ではLeanに戻り、より長い証明を書きます。

## 機能の種類

Lean では、@sec:russell-paradox のように、各オブジェクトにタイプがあります。自然数は `ℕ` 型を形成し、実数は `ℝ` 型を形成します。 `α` と `β` の 2 つのタイプの場合、`α` から `β` までの関数は、`α → β` と書かれた新しいタイプを形成します。したがって、数値と同様に、関数にも型があります。 Lean は `fun` という単語を含むルールを記述し、その後に括弧なしで引数を記述することで関数を適用します。

```lean
def double : ℕ → ℕ := fun n => 2 * n

#eval double 7          -- 14
#eval (fun n : ℕ => n ^ 2) 7   -- 49
```

最初の行は、`ℕ` から `ℕ` への関数 `double`、ルール $n \mapsto 2n$ を定義します。 `#eval double 7` の行は、Lean に $\operatorname{double}(7)$ を計算するように要求します。 `--` 以降のテキストは読者へのコメントです。

Lean のすべての関数には `α → β` 型があるため、@def:function が求めるように、すべての関数にはドメインとコドメインがあります。Lean関数は全体的なものであり、そのドメインの各要素に値があります。たとえば、Leanは `ℕ` で減算を定義し、`ℕ` から外れないようにし、`2 - 5` は `0` を与えます。これは整数の減算ではありません。@ex:fun-not-functions はその理由を説明します。$\mathbb{N}$ では、学校のルール $x \mapsto x - 5$ は、$x = 2$ の $\mathbb{N}$ では値を持ちません。

構成はシンボル `∘` で、順序は @def:composition と同じです。`(g ∘ f) x` は `g (f x)` です。恒等関数は `id` です。

## Mathlib の単射法と全射法

Mathlib は、@sec:injective-surjective のプロパティをほぼ一語一語定義します。簡略化した定義は次のようになります。

```lean
def Function.Injective (f : α → β) : Prop :=
  ∀ a₁ a₂, f a₁ = f a₂ → a₁ = a₂

def Function.Surjective (f : α → β) : Prop :=
  ∀ b, ∃ a, f a = b

def Function.Bijective (f : α → β) : Prop :=
  Function.Injective f ∧ Function.Surjective f
```

タイプ `Prop` はステートメントのタイプです。したがって、`Function.Injective f` は `f` に関するステートメントであり、その証明は、「すべての `a₁` および `a₂` について、`f a₁ = f a₂` の場合は `a₁ = a₂`」というステートメントの証明です。記号 `∀`、`∃`、`→`、`∧` は、第 1 章と第 2 章の「すべてに対して」、「存在する」、「暗黙的に」、「および」を意味します。

関数 `double` が単射であることの証明は次のとおりです。

```lean
example : Function.Injective double := by
  intro a b h
  have h2 : 2 * a = 2 * b := h
  omega
```

`by` という単語は戦術による証明を開始します。各戦術は 1 つのステップであり、Lean は各ステップの前後に目標を示します。戦術 `intro a b h` は、@sec:injective-surjective のすべての単射証明の最初の行です。「$a$ と $b$ を $\operatorname{double}(a) = \operatorname{double}(b)$ の自然数とする」。仮説 `h` は `double a = double b` と言います。 `have` の行は、それを `2 * a = 2 * b` と言い換えており、これが `double` の意味です。戦術 `omega` は証明を終了します。これは、整数および自然数における一次方程式および不等式の決定手順であり、$2a = 2b$ が $a = b$ を強制法することがわかります。

## 注射の複合体

次に、Leanで @prop:comp-injective を証明します。このステートメントは、任意の 3 つのタイプ `α`、`β`、`γ`、および任意の関数 `f : α → β` および `g : β → γ` 用です。

```lean
example {α β γ : Type} (f : α → β) (g : β → γ)
    (hf : Function.Injective f) (hg : Function.Injective g) :
    Function.Injective (g ∘ f) := by
  intro a b h      -- h : (g ∘ f) a = (g ∘ f) b
  apply hf         -- goal: f a = f b
  apply hg         -- goal: g (f a) = g (f b)
  exact h
```

@prop:comp-injective の証明と 1 行ずつ比較してください。

- `intro a b h` は言います: $a, b \in A$ を $(g \circ f)(a) = (g \circ f)(b)$ にしましょう。
- 今の目標は`a = b`です。仮説 `hf` は、`f a = f b` が `a = b` を意味すると述べています。戦術 `apply hf` はこれを逆に使用します。`a = b` を証明するには、`f a = f b` を証明するだけで十分です。
- 同様に、`apply hg` は目標 `f a = f b` を `g (f a) = g (f b)` に削減します。
- `∘` の定義により `(g ∘ f) a` は `g (f a)` となるため、この目標は仮説 `h` です。戦術 `exact h` は証明を閉じます。

本の校正は、$g(f(a)) = g(f(b))$ から $f(a) = f(b)$ へ、そして $a = b$ へと進みました。Lean証明は、目標 $a = b$ から仮説まで逆方向に進みます。どちらの方向も正しく、Lean ユーザーは `apply` を逆方向に使用することがよくあります。 Mathlib ではこの結果が `Function.Injective.comp` という名前で保存されているため、実際の証明は `hg.comp hf` という 1 行になります。 Mathlib には @prop:comp-surjective に対する `Function.Surjective.comp` もあり、@exr:fun-lean-surjective-comp ではその証明を書くように求められます。

## イメージ、プリイメージ、および反転

セット `S : Set α` の場合、Mathlib はイメージを `f '' S` として書き込み、`T : Set β` のプリイメージを `f ⁻¹' T` として書き込みます。引用符は、これらのシンボルを要素への関数の適用 `f x` から分離します。 「$a \in f^{-1}(T)$ は $f(a) \in T$ を意味する」というルールが定義上成り立ち、Mathlib ではこれを `Set.mem_preimage` と呼びます。

左の反転はステートメント `Function.LeftInverse g f` で、`∀ x, g (f x) = x` となります。 @prop:left-inverse-injective の最初の部分は補題 `Function.LeftInverse.injective` です。 @thm:bijective-iff-inverseは`Function.bijective_iff_has_inverse`です。 Mathlib は、@sec:inverse-functions のように、単射関数の左逆関数も作成します。その構造は `Function.invFun` であり、選択公理を使用して要素を選択します。

::: check chk:fun-lean
1. 関数`fun n : ℕ => n + 1`の型は何ですか? `#eval (fun n : ℕ => n + 1) 4` は何を印刷しますか?
2. 「$\mathbb{N}$から$\mathbb{N}$への関数$n \mapsto n + 1$は単射である」という文をLeanで`Function.Injective`で書きます。
3. 射出の合成の証明で、ゴール `a = b` から始めると、`apply hf` の次のゴールは何ですか?
:::
