---
title: タイプとしての命題
---

ステートメントは `Prop` のタイプであり、証明はそのタイプの用語です。このセクションでは、論理の各接続詞をこのように読み取ります。論理の規則は用語を構築するための規則となり、証明のチェックは型のチェックになります。

## 含意は関数型です

$p \to q$ の証明は、$p$ の証明を $q$ の証明に変えます。 Lean では、これは関数であり、ステートメント `p → q` は `p` から `q` までの関数タイプです。証明を使用するには、それを適用します。これを作成するには、`fun` と書き込みます。

```lean
example (p q : Prop) (hp : p) (hpq : p → q) : q := hpq hp
example (p q r : Prop) : (p → q) → (q → r) → p → r :=
  fun hpq hqr hp => hqr (hpq hp)
```

最初の行は手口です。アプリケーション `hpq hp` のタイプは `q` です。 2 行目は含意の連鎖規則であり、その証明は 2 つの関数の合成です。ここで、矢印は「暗示」と「機能」を同時に意味しており、Leanはこの 2 つを区別していません。

::: definition def:typ-propositions-as-types (Propositions as types) {lean="none: a way to read the logic of Lean, not a declaration"}
**タイプとしての命題** は、各ステートメント $p$ がタイプであり、$p$ の証明がタイプ $p$ の項である読み取りです。ステートメントは、その型に項がある場合は true、$p \to$ `False` 型の項がある場合は false になります。 $p$ の証明をチェックすることは、用語のタイプが $p$ であることをチェックすることです。
:::

この読み方はカリー＝ハワード対応とも呼ばれます。カリーは 1930 年代にそれを含意の公理として捉え、ハワードは 1969 年の [@howard1980] の原稿で直観主義的論理全体についてそれを示しました。Leanでは、2 つのシステム間の対応関係はありません。システムは 1 つあり、ロジックはその一部です。

## 接続詞

それぞれの接続詞は型であり、その用語を構築するためのルール (*導入*) とそれを使用するためのルール (*消去*) があります。 @fig:typ-connectives-table にそれらがリストされています。

::: figure fig:typ-connectives-table {fig=f4-typ-connectives-table width=1.0}
タイプとしての接続詞。各接続詞について、表にはLean形式、それを証明する用語 (導入)、およびその証明の使用方法 (消去) が示されています。 Implication と `∀` は関数タイプであり、`∧` はペアのタイプです。 `∨` 型には 2 つのコンストラクターがあり、`False` には項がありません。タイプ `¬p` は `p → False`、`∃` は証人と証拠のペアのタイプです。
:::

$p \wedge q$ の証明は、$p$ の証明と $q$ の証明のペアです。 `And.intro hp hq` またはブラケット `⟨hp, hq⟩` を使用して組み立て、`h.1` および `h.2` を使用して分解します。

```lean
#check @And.intro
example (p q : Prop) (h : p ∧ q) : q ∧ p := ⟨h.2, h.1⟩
```

```text
@And.intro : ∀ {a b : Prop}, a → b → a ∧ b
```

$p \vee q$ の証明は、タグ「左」が付いた $p$ の証明、またはタグ「右」が付いた $q$ の証明 (`Or.inl hp` または `Or.inr hq`) です。これを使用するには、それぞれの場合に目標の証拠を提示します。それが `Or.elim` ルールであり、F1 の事例による証明です。

```lean
#check @Or.elim
example (p q : Prop) (h : p ∨ q) : q ∨ p :=
  h.elim (fun hp => Or.inr hp) (fun hq => Or.inl hq)
```

```text
@Or.elim : ∀ {a b c : Prop}, a ∨ b → (a → c) → (b → c) → c
```

ステートメント `False` は項のないタイプであるため、証明がありません。 `False` の証明から、次のことがわかります。 `False.elim h` には、要求された任意の型があります。否定は新しい接続詞ではありません。ステートメント `¬p` は、$p$ の証明を `False` の証明に変換する関数 `p → False` として定義されます。

```lean
#print Not
example (p : Prop) (hp : p) : ¬¬p := fun hnp => hnp hp
example (p q : Prop) (hp : p) (hnp : ¬p) : q := (hnp hp).elim
example (p q : Prop) : p ∧ q ↔ q ∧ p :=
  ⟨fun h => ⟨h.2, h.1⟩, fun h => ⟨h.2, h.1⟩⟩
```

```text
@[implicit_reducible] def Not : Prop → Prop :=
fun a => a → False
```

`@[implicit_reducible]` タグは、Lean が定義をどの程度容易に展開するかを設定しますが、その意味は変わりません。 $p$ からの $\neg\neg p$ の証明は、$\neg p$ の証明 `hnp` を取得し、それを `hp` に適用します。逆の $\neg\neg p \to p$ には、`False` への関数には取り出せる $p$ の証明がないため、このセクションの規則による証明はありません。Leanは、選択公理から導かれる除外中間である `Classical.em` でそれを証明します (第 3 章)。等価性 `p ↔ q` は、2 つの意味のペアです。

$\exists x, P\,x$ の証明は、証人 $a$ と $P\,a$ の証明のペアです。これを使用するには、戦術証明で `match` または `obtain` を使用して、ペアから証人と証明を取り出します。

```lean
example : ∃ n : ℕ, n + n = 6 := ⟨3, rfl⟩
example (P : ℕ → Prop) (h : ∃ n, P n ∧ P (n + 1)) : ∃ n, P n :=
  match h with
  | ⟨n, hn, _⟩ => ⟨n, hn⟩
```

最後の接続詞は `∀` です。 `∀ x, P x` の証明は依存関数 (@sec:typ-dependent) であり、アプリケーションで使用します。

## 戦術構築用語

F1 の戦術の証明も用語を構築します。各戦術は用語の一部を追加し、最後に Lean が用語全体をステートメントと照合します。コマンド `#print` はこの用語を示します。

```lean
theorem F4.and_swap (p q : Prop) (h : p ∧ q) : q ∧ p := by
  constructor
  · exact h.2
  · exact h.1

#print F4.and_swap
```

```text
theorem F4.and_swap : ∀ (p q : Prop), p ∧ q → q ∧ p :=
fun p q h => ⟨h.right, h.left⟩
```

戦術 `constructor` は `And.intro` を選択し、各 `exact` が 1 つの引数を埋めました。第 3 章では、この観点から戦術を検討します。

## 無関係性の証明

`Type` の型にはさまざまな用語が含まれる可能性があり、その違いが重要です。`2 : ℕ` と `3 : ℕ` は同じ数値ではありません。ステートメントには多くの証明を含めることもできますが、Lean ではそれらはすべて同等です。これは **無関連性の証明** です。`p : Prop` の場合、`h₁ h₂ : p` の任意の 2 つの項は等しいです。

::: proposition prop:typ-proof-irrelevance (無関係性の証明)
各 `p : Prop` およびすべての `h₁ h₂ : p`、`h₁ = h₂`。
:::

::: proof
証明は`rfl`です。カーネルは、同じステートメントの任意の 2 つの証明を同じ項として扱うため、定義により方程式が成り立ちます。

```lean
example (p : Prop) (h₁ h₂ : p) : h₁ = h₂ := rfl
#check @proof_irrel
```

```text
@proof_irrel : ∀ {a : Prop} (h₁ h₂ : a), h₁ = h₂
```
:::

ルールには用途があります。 `Fin 3` の項は、数値と、それが 3 未満であるという証明のペアです。証明の無関係性により、そのような 2 つのペアは、証明が何であれ、それらの数字が等しい場合には等しいです。ルールがなければ、`Fin 3` は 3 つ以上の項を持つ可能性があります。

## タイプチェッカー

証明をチェックするとは、項の型を計算し、それをステートメントと比較することです。変数、`fun`、およびアプリケーションから構築された項の場合、計算は形式ごとに 1 つずつ、3 つのルールに従います。 *コンテキスト* $\Gamma$ は、スコープ内の変数とその型をリストします。

::: algorithm alg:typ-type-check (簡単な用語の型チェック)
1. コンテキスト $\Gamma$ と用語 $t$ が与えられた場合
2. $t$ が変数 $x$ の場合、$\Gamma$ の $x$ の型を返します。$x$ が $\Gamma$ にない場合は失敗します。
3. $t$ が `fun (x : A) => b` の場合
4. | $x : A$を追加した$\Gamma$の$b$をチェックし、そのタイプ$B$を取得します
5. | $A \to B$を返す
6. $t$ がアプリケーション $f\,u$ の場合
7. | $f$ をチェックし、そのタイプ $F$ を取得します。 $u$ をチェックし、そのタイプ $A$ を取得します
8. |この $A$ に対して $F$ が $A \to B$ である場合、$B$ を返します。それ以外の場合は失敗します
:::

プログラム `examples/F4/stlc` は、単純な型 (基本型 $p, q, r, \dots$、矢印、積 $\times$、および合計 $+$) に対して、これを Go で実行します。ペア、射影、`inl`、`inr`、`case` には同じ形式のルールがあります。上記の 3 つのルールは次の行です。

```go file=examples/F4/stlc/stlc.go region=fun-app
case "var": // a variable has the type that the context gives it
    if a, ok := g[t.Name]; ok {
        return a, nil
    }
    return nil, fmt.Errorf("unknown variable %s", t.Name)
case "fun": // fun (x : A) => body has type A -> B if body : B when x : A
    b, err := Check(g.with(t.Name, t.Ann), t.A)
    if err != nil {
        return nil, err
    }
    return Arrow(t.Ann, b), nil
case "app": // f u has type B if f : A -> B and u : A
    f, err := Check(g, t.A)
    if err != nil {
        return nil, err
    }
    u, err := Check(g, t.B)
    if err != nil {
        return nil, err
    }
    if f.Kind != "->" {
        return nil, fmt.Errorf("%s is not a function type", f)
    }
    if !Equal(f.Left, u) {
        return nil, fmt.Errorf("argument has type %s but %s is expected", u, f.Left)
    }
    return f.Right, nil
```

基本型をステートメントとして読み取り、チェッカーは $\to$、$\wedge$、$\vee$ のロジックで証明をチェックします。 `fun (x : p) => fun (y : q) => x` という用語は $p \to q \to p$ という型になるため、これはトートロジーの証明となります。プログラムのテストでは、5 つのそのような証明と 5 つの間違った用語がチェックされ、それぞれがメッセージで拒否されます。 Lean のカーネルは、より多くの形式の用語、ユニバース、帰納型を使用して同じ作業を行います。第 3 章では、カーネルが何をチェックするかについて説明します。

::: check chk:typ-propositions
1. `(p → q) → ¬q → ¬p` 型の項を与えてください。
2. `fun (h : p ∧ q) => h.1`のタイプは何ですか?
3. `Prop` の項が 1 つのステートメントの 2 つの証明を区別できないのはなぜですか?
:::
