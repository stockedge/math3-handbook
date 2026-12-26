---
title: 「無関連性の証明とサブシングルトンの除去」
---

Leanは証拠の無関係性を維持し、それをコンバージョンへと導きます。このセクションではルールを述べ、あらゆる種類に排除できる命題を見つけ、`∃` が証人を隠すことを示します。

## 変換における無関係性

Lean の変換チェックには、タイプ (`p : Prop` と `h₁ h₂ : p` の場合は `h₁ ≡ h₂`) を調べるルールがあります。このルールは**定義上の無関係**です。 F4 は証明が定理として無関係であると述べた (@prop:typ-proof-irrelevance)。 Leanでは`rfl`で成立します。

::: proposition prop:univ-irrelevance (リーンにおける無関係性の証明)
1. `p : Prop` と `h₁ h₂ : p` の場合は、`rfl : h₁ = h₂`。定理 `proof_irrel : ∀ {a : Prop} (h₁ h₂ : a), h₁ = h₂` がこれを示しています。
2. クラス `Subsingleton α`、`Subsingleton.elim : ∀ (a b : α), a = b` の各タイプ `α` について、各命題はこのクラスにあります。
:::

::: proof
パート 1 では、`rfl : h₁ = h₁`、タイプ `h₁ = h₁` はルールにより定義上 `h₁ = h₂` と等しいため、変換ルールにより `rfl : h₁ = h₂` が与えられます。パート 2 では、クラス `Subsingleton α` は 1 つのフィールドを保持し、`α` の任意の 2 つの項が等しいことを証明し、`Subsingleton.elim` はそれを返します。命題 `p` の場合、パート 1 でこのフィールドが提供されます。
:::

::: lean prop:univ-irrelevance
:::

`Eq` の場合、ルールは `a = a` の各証明を `rfl` と等しくし、それに沿った転送は何も行いません (@exr:univ-subsingleton-proof)。第 11 章では、型理論が K と呼ぶこの規則に戻ります。

## どの命題が Type に削除されるか

::: definition def:univ-subsingleton-elim (サブシングルトンの除去)
相互ブロックの一部ではない `Prop` (@def:indt-declaration) の帰納的宣言では、コンストラクターがない場合、または引数がすべて証明またはインデックスである 1 つのコンストラクターがある場合、**サブシングルトン削除**が許可されます。ここで、証明は型が命題である引数であり、インデックスはコンストラクターの結果型のインデックスの 1 つです。 Lean は、そのような命題に、各レベル `u` の `Sort u` への動機を持つリカーサーを与えます。他のすべての帰納的命題は、`Prop` のみへの動機を持つ再帰子を取得します。
:::

::: lean def:univ-subsingleton-elim
:::

したがって、`False` (コンストラクターなし)、`True`、`And` (2 つの証明)、`Eq` (引数なし)、および `Acc` では大規模な消去が可能になります。 `Acc.intro (x : α) (h : ∀ y, r y x → Acc r y) : Acc r x` の場合、引数 `x` は結果のインデックスであり、`h` は証明です。これは、@prop:indt-acc が十分に根拠のある再帰によって関数を定義するために使用した大幅な削除です。 `Or` には 2 つのコンストラクターがあります。 `Exists.intro (w : α) (h : p w)` では、証人 `w` はデータであり、`Exists p` にはインデックスがないため、インデックスではありません。 @fig:univ-elimination が表を示します。

::: figure fig:univ-elimination {fig=f7-univ-elimination width=1.0}
どの帰納命題が `Type` に消去されますか。各行には、命題、そのコンストラクターの数、インデックスではなくデータであるコンストラクターの引数、および判定が示されます。最初の 5 行は青で表示され、すべてのソートに除外されます。オレンジ色の最後の 4 つは、`Prop` のみに除外されます。
:::

::: theorem thm:univ-subsingleton (Subsingleton elimination is safe) {lean="none: the terms and the definitional equality of inductive propositions are not defined in Lean"}
帰納的命題 $T$ で、1 つのコンストラクター $c$ を使用してサブシングルトン消去ができるようにします。 $c\,\vec{a}$ と $c\,\vec{b}$ が同じタイプ $T\,\vec{p}\,\vec{\imath}$ を持つ場合、各 $k$ は $a_k \equiv b_k$ になります。したがって、$T.\mathrm{rec}\,\vec{f}\,(c\,\vec{a})$ と $T.\mathrm{rec}\,\vec{f}\,(c\,\vec{b})$ の ι-reduct は定義上等しいです。
:::

::: proof
$k$ では $a_k \equiv b_k$ を帰納法で示します。 $a_k$が証明の場合、その型は$k$番目の引数の型に$a_1, \dots, a_{k-1}$を入れたものとなり、$b_k$の型は$b_1, \dots, b_{k-1}$と同じになります。これらのタイプは帰納法仮説により等しいため、無関連性により $a_k \equiv b_k$ となります。それ以外の場合、$a_k$ は結果の $j$ 番目のインデックスであるため、$c\,\vec{a}$ のタイプの $j$ 番目のインデックスは $a_k$ となり、$c\,\vec{b}$ のタイプの $j$ 番目のインデックスは $b_k$ になります。どちらのタイプも$T\,\vec{p}\,\vec{\imath}$なので$a_k \equiv \imath_j \equiv b_k$になります。ここでは、適用時に定数 $T$ の引数が等しいことを使用します。これは、チャーチとロッサーの定理による正規形に当てはまります。 ι-reduct は、再帰引数ごとに 1 つの再帰呼び出しが続く $f\,\vec{a}$ です (@def:indt-recursor)。 $\vec{a}$ の各ピースは $\vec{b}$ のピースと等しいため、削減額は等しくなります。
:::

無関連性により $c\,\vec{a} \equiv c\,\vec{b}$ が作成され、定理によれば再帰関数は一致します。 `Or` の場合、@thm:univ-no-large-or の 2 つの削減は `true` と `false` であり、この合意は失敗します。条件は構文テストであるため、一部の安全な宣言が拒否されます。 `Ev n` には、各 `n` に対して最大 1 つの証明がありますが、コンストラクターが 2 つあり、Leanでは大規模な消去が行われません。 `Acc` の大規模な削除にもコストがかかります。定義上の証明が無関係であるため、Lean [@carneiro2019] の変換が決定不能になります。

テストは、`examples/F7/indt` の宣言に対する `examples/F7/univ` の `LargeElim` です。

::: algorithm alg:univ-subsingleton (サブシングルトンテスト)
入力: 帰納的宣言。出力: あらゆる種類に排除できるかどうか、理由とともに。

1. 宣言が `Prop` にない場合は、「はい」と答えてください。
2. コンストラクターがない場合は、「はい」と答えます。 2 つ以上ある場合は、「いいえ」と答えてください。
3. 1 つのコンストラクターの各引数について: その型が命題の場合は続行します。それが結果のインデックスの 1 つである場合は続行します。それ以外の場合は「いいえ」と答え、引数に名前を付けます。
4. はい、と答えてください。
:::

::: lean alg:univ-subsingleton
:::

ステップ 3 は `LargeElim` のループです。引数は、その型の先頭が `props` にある場合、つまり、宣言されている型である `Prop` で終わる型のパラメーター、`True`、`False`、または `Eq` にある場合に証明としてカウントされます。

```go file=examples/F7/univ/subsingleton.go region=univ-subsingleton
args, res := d.Args(d.Ctors[0])
idx := res.Args[len(d.Params):]
for _, a := range args {
    if _, r := indt.Spine(a.Ty); props[r.Head] {
        continue // a proof: its type is a proposition
    }
    if !occursIn(a.Name, idx) {
        return false, fmt.Sprintf("the argument %s : %s is data, not an index", a.Name, a.Ty)
    }
}
return true, "one constructor, every argument a proof or an index"
```

`univ -sub` プリント

```text
True      every sort  one constructor, every argument a proof or an index
False     every sort  no constructor
Eq        every sort  one constructor, every argument a proof or an index
And       every sort  one constructor, every argument a proof or an index
Acc       every sort  one constructor, every argument a proof or an index
Or        Prop only   2 constructors
Exists    Prop only   the argument w : α is data, not an index
Nonempty  Prop only   the argument val : α is data, not an index
Ev        Prop only   2 constructors
```

そしてLeanは各行で同意します。`True.rec`、`False.rec`、`Eq.rec`、`And.rec`、`Acc.rec` の動機は `Sort u_1` に着地し、他の 4 つの動機は `Prop` に着地します。

## 存在するものは切り捨てられます

::: proposition prop:univ-exists-truncated (存在はその証人を隠す)
`α : Sort u`、`p : α → Prop`、`β : Sort v`とします。すべての `f : (∃ x, p x) → β` は、すべての `h₁ h₂ : ∃ x, p x` について `f h₁ ≡ f h₂` を満たします。したがって、`p a` と `p b` が `a ≠ b` で成り立つ場合、関数 `w : (∃ x, p x) → α` は `x` と `h : p x` ごとに `w ⟨x, h⟩ = x` を持ちません。
:::

::: proof
タイプ `∃ x, p x` は命題であるため、無関係により `h₁ ≡ h₂`、合同により `f h₁ ≡ f h₂` となります。 `w` が存在する場合は、`a = w ⟨a, h_a⟩`、`w ⟨a, h_a⟩ ≡ w ⟨b, h_b⟩`、`w ⟨b, h_b⟩ = b`、つまり `a = b` になります。
:::

::: lean prop:univ-exists-truncated
:::

したがって、`∃ x, p x` は証人が存在することを記録し、Leanの用語は証人を読み戻しません。これはサブタイプ `{x // p x}` を命題に切り詰めたもので、`Nonempty α` は `α` を切り詰めたものです。第 12 章の公理 `Classical.choice : Nonempty α → α` は一方通行です。

::: check chk:univ-irrelevance
1. `Nonempty α` はサブシングルトンの削除を許可しますか?これは、`Nonempty α` から `α` への関数について何を示していますか?
2. `h₄ : 4 > 3` と `h₅ : 5 > 3` を `f : (∃ n : ℕ, n > 3) → ℕ` とします。 @prop:univ-exists-truncated は `f ⟨4, h₄⟩` と `f ⟨5, h₅⟩` について何と言っていますか?
:::
