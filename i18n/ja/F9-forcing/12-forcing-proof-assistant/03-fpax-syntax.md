---
title: データとしての数式と証明
---

ペアリングの公理 $\forall x\, \forall y\, \exists z\, \forall w\, (w \in z \leftrightarrow w = x \vee w = y)$ を文字なしで書きます。量化子に外側から番号を付けます。最初の量化子は変数 $0$ をバインドし、次の量化子は変数 $1$ をバインドします。すると$\forall\, \forall\, \exists\, \forall\, (3 \in 2 \leftrightarrow 3 = 0 \vee 3 = 1)$となります。何も失われません。数式は葉に数字を持つ有限の木になり、プログラムはそれを保存し、比較し、その符号を数えることができます。

## 数式は用語です

Lean にペアリングについて伝える方法は 2 つあります。最初の方法では、プログラムの文を記述します。タイプ `ZFSet` のすべての $x$ および $y$ に対して、プロパティを持つ $z$ があります。証明することはできますが、プログラムは「量化子がいくつあるか」を尋ねることはできません。

2 番目の方法では、*式のタイプ* を定義します。$2$ は $\mathbb{N}$ の項であるため、ペアリングの公理はこのタイプの項の 1 つです。これはロジックの**深い埋め込み**です。 「CH の証明はありません」はオブジェクトとしての公式と証明について語っているので、それが必要です。

Mathlib には、一次言語ごとに数式の種類があります。ここにペアリングの公理があります。

```lean
open FirstOrder Language

inductive MemRel : ℕ → Type
  | mem : MemRel 2

def setLang : Language := ⟨fun _ => Empty, MemRel⟩

abbrev F (n : ℕ) := setLang.BoundedFormula Empty n

def v {n : ℕ} (i : Fin n) : setLang.Term (Empty ⊕ Fin n) := .var (.inr i)

def mem {n : ℕ} (i j : Fin n) : F n :=
  Relations.boundedFormula₂ (L := setLang) MemRel.mem (v i) (v j)

def pairing : setLang.Sentence :=
  ∀' ∀' ∃' ∀' (mem 3 2 ⇔ ((v 3 =' v 0) ⊔ (v 3 =' v 1)) : F 4)
```

`setLang` 言語には関数記号がなく、関係記号が 1 つあり、2 か所あります。 `F n` は、変数 $0, \dots, n-1$ を自由にできる式のタイプです。 `∀'` のような小さなストロークの記号は式を構築します。彼らは真実については何も言いません。

真実はそれ自体の定義です。 Mathlib の `M ⊨ φ` は、@def:fol-satisfaction の再帰により、構造 `M` が `φ` を満たすことを示します。 `ZFSet ⊨ pairing` を証明するには、この定義を展開し、`ZFSet` のペアの定理を使用します。

## 証明も用語です

Mathlib にないのは、派生のタイプです。私たちは、2026 年 12 月 25 日にそのソースであるバージョン 4.36.0 を検索しました。公式、真実、理論、コンパクト性定理はありますが、微積分はありません。そこで、一つ書きます。簡潔にするために、記号 $\bot$、$\in$、$=$、$\to$、および $\forall$ のみを使用します。その他は略語です。$\neg \varphi$ は $\varphi \to \bot$、$\exists x\, \varphi$ は $\neg \forall x\, \neg \varphi$、$\varphi \wedge \psi$ は $\neg(\varphi \to \neg \psi)$ です。

```lean
inductive Fml : ℕ → Type
  | fls {n} : Fml n
  | mem {n} (i j : Fin n) : Fml n
  | eq {n} (i j : Fin n) : Fml n
  | imp {n} (φ ψ : Fml n) : Fml n
  | all {n} (φ : Fml (n + 1)) : Fml n
```

ここでは、Lean 3 のプロジェクトと同じように、*内部* から変数を数えます。量化子の後ろでは、新しい変数の番号は $0$ で、古い変数は 1 つずつ増えます。

式のセット $\Gamma$ からの導出には 8 つのルールが使用されます。 $\Gamma \vdash \varphi$ と書き、$\Gamma \cup \{\varphi\}$ の場合は $\Gamma, \varphi$ と書きます。

|ルール |場合 |その後 |
|---|---|---|
|斧 | $\varphi \in \Gamma$ | $\Gamma \vdash \varphi$ |
|インプイ | $\Gamma, \varphi \vdash \psi$ | $\Gamma \vdash \varphi \to \psi$ |
|インペ | $\Gamma \vdash \varphi \to \psi$ および $\Gamma \vdash \varphi$ | |
|らあ | $\Gamma, \neg \varphi \vdash \bot$ | $\Gamma \vdash \varphi$ |
|すべて私 |新しい変数 $x$ の場合は $\Gamma \vdash \varphi(x)$ | |
|すべてE | $\Gamma \vdash \forall x\, \varphi(x)$ | $\Gamma \vdash \varphi(y)$ |
|等価 | | $\Gamma \vdash x = x$ |
|エクイ | $\Gamma \vdash x = y$ および $\Gamma \vdash \varphi(x)$ | |

この言語には変数以外の用語がないため、allE は変数 $y$ を $\varphi$ に代入します。 Lean では、テーブルは 8 行からなる 1 つの定義です。以下に、$\to$ と $\forall$ を含む 4 つの行を示します。全文は解決策にあり、最後の質問の答えは以下にあります。

```lean
  | impI {n} {Γ : Set (Fml n)} {φ ψ} : Prf (insert φ Γ) ψ → Prf Γ (imp φ ψ)
  | impE {n} {Γ : Set (Fml n)} {φ ψ} : Prf Γ (imp φ ψ) → Prf Γ φ → Prf Γ ψ
  | allI {n} {Γ : Set (Fml n)} {φ} : Prf (map Fin.succ '' Γ) φ → Prf Γ (all φ)
  | allE {n} {Γ : Set (Fml n)} {φ} (i) : Prf Γ (all φ) → Prf Γ (inst φ i)
```

`allI` の行では、セット $\Gamma$ が 1 つ上に移動されるため、変数 $0$ はその式には現れません。これは、算術として書かれた書籍 @def:fnd-eigenvariable の「$x$ が新しい」という条件です。 `allE` では、`inst φ i` は、$0$ の代わりに変数 $i$ を使用した $\varphi$ になります。 F2 の微積分には符号が多いため、より多くのルールがあります。上記の略語については、8 から導き出すことができます。違いが 1 つあります。自由変数がないと、ルールは何かが存在することを証明できません。 ZFC の公理がそう言っているので、ZFC にとっては何も変わりません。

::: example ex:fpax-derivation (すべてのセットを含むセットはありません)
どのセットもそれ自体の要素ではないと仮定します。この場合、すべてのセットを含むセットはありません: $\forall x\, \neg\, x \in x \ \vdash\ \forall x\, \neg \forall y\; y \in x$。 @fig:fpax-syntax は、導出をツリーとして示します。 $x$ を修正し、$\forall y\; y \in x$ とします。 $y = x$ を入れて、$x \in x$ を取得します。公理は $\neg\, x \in x$ という矛盾を与えます。 Lean では、証明は木の形状を持つ 1 つの項です。 `mem 0 1` では、番号 $0$ は $y$、$1$ は $x$ になります。

```lean
theorem no_universal_set :
    Prf (n := 0) {all (neg (mem 0 0))} (all (neg (all (mem 0 1)))) :=
  .allI (.impI (.impE
    (.allE (φ := neg (mem 0 0)) 0 (.ax (.inr ⟨_, rfl, rfl⟩)))
    (.allE (φ := mem 0 1) 0 (.ax (.inl rfl)))))
```
:::

::: figure fig:fpax-syntax {fig=f9-fpax-syntax width=0.9}
@ex:fpax-derivationの派生。葉は上部にあり、結果は下部にあります。各ボックスの右側にルールがあります。影付きの式は、仮説として使用する 2 つの式、つまり公理と impI で削除される式です。
:::

## 独立宣言

::: definition def:fpax-independence-statement (独立した文)
$T$ を文のセット、$\varphi$ を文とします。次に、$T$ からの $\varphi$ の導出がなく、$T$ からの $\neg \varphi$ の導出がない場合、$\varphi$ は $T$ から *独立しています。
:::

```lean
def Independent (T : Set (Fml 0)) (φ : Fml 0) : Prop :=
  ¬ Prf T φ ∧ ¬ Prf T (neg φ)
```

証明助手が示さなければならない定理は `Independent ZFC CH` です。完全なステートメントには、さらに 2 つの定義、セット `ZFC : Set (Fml 0)` とセンテンス `CH : Fml 0` が必要です。集合は無限ですが、その定義は短いです。分離のスキーマは、式を受け取って文を与える *関数* であり、セットにはそのすべての値が含まれます。 Lean 3 では、行は `theorem independence_of_CH : independent ZFC CH_f` となり、これら 2 つの定義はファイル `zfc.lean` および `zfc_expanded.lean` にあります。

Mathlib が持つ部分を使用して、別の定理を述べることができます。CH は、ZFC の一部のモデルでは成り立ちますが、他のモデルでは成り立ちません。完全性定理 (@thm:henk-completeness) からも同じことが言えますが、この定理を知っておく必要があります。

導出がないことをどうやって証明するのでしょうか?健全性あり。各ルールが真の式から真の式につながる場合、$T$ からの導出により、$T$ が真である場合はどこでも真となる式 (@thm:fnd-soundness) が得られます。したがって、$T$ が true で、$\varphi$ が false である 1 つの構造 (@cor:fnd-countermodel) で十分です。セクション 12.5 では、「true」と「false」の代わりにブール代数の値を使用して、健全性を再度証明します。

::: check chk:fpax-syntax
1. $\exists x\, \forall y\, \neg\, y \in x$ を外側から 1 回、内側から 1 回ずつ数えて数字で書きます。
2. ZFC の式を記述する場合、なぜ `Fml` に「無限の式リストごとに式」というルールを持たせないのでしょうか?
3. ルール allI が $x$ が新しいという条件を忘れたとします。では、$\{x \in x\}$ からどの式を導き出すことができますか?また、これが間違っているのはなぜですか?
4. ソリューションでルールの全文を見つけてください。式がそれ自体から導出できると述べているのはどの行ですか?
:::
