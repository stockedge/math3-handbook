---
title: 「型としての 2 次ロジック」
---

第 3 章では、単純な型を公式として、項を証明として読みます。システム F を同じように読み取ると、型変数 $X$ が命題の変数であり、$\forall X.A$ がすべての命題 $X$ に対して $A$ が成り立つというロジックが得られます。

## ロジック

**2 次命題論理** には @def:sysf-types の式があり、$X, Y, \dots$ が命題変数として読み取られます。自然演繹におけるそのルールは、第 3 章の $\to$ のルールと $\forall$ の 2 つです。 $A$ から、オープン仮定で $X$ が自由でない場合は、$\forall X.A$ を推論し、$\forall X.A$ から、任意の式 $B$ について $A[X := B]$ を推論します。システム F の入力規則の用語を消去したものです。 ${\forall}\mathrm{I}$ の副条件は、命題にわたる変数の場合の F2 (@def:fnd-eigenvariable) の固有変数条件です。 @thm:cuho-curry-howard の証明は 2 つの新しいルールに従って行われます。式 $A$ は、$x_1 : B_1, \dots, x_k : B_k \vdash M : A$ を伴う項 $M$ がある場合に、仮定 $B_1, \dots, B_k$ から正確に導出できます。

${\forall}\mathrm{E}$ のインスタンス $B$ は、$\forall X.A$ 自体 (@sec:sysf-impredicative) を含む式を含め、任意の式にすることができます。

## 接続詞

ロジックには $\to$ と $\forall$ のみがあります。他の接続詞は @def:sysf-encoding のタイプで、数式として読み取られます。$A \wedge B$ は積、$A \vee B$ は合計、$\bot$ は空のタイプです。存在量化子がもう 1 つあります。
$$ \exists Y.A = \forall X.(\forall Y.A \to X) \to X, \qquad X \text{ not free in } A. $$
それぞれの定義は、接続詞が何に適しているかを示しています。 $A \vee B$ の証明は、$A$ からの $X$ の証明と、$B$ からの $X$ の証明から、任意の $X$ を証明する方法です。 $\exists Y.A$ の証明は、任意の $Y$ に対する $A$ から続く $X$ を証明します。

::: proposition prop:sysf-connectives (定義された接続詞)
これらの定義により、$\wedge$、$\vee$、$\bot$、および $\exists$ の導入ルールと削除ルールがシステム F で導出されます。
1. $\Gamma \vdash M : A$ と $\Gamma \vdash N : B$ の場合は、$\Gamma \vdash \Lambda X.\lambda k{:}A \to B \to X.k\,M\,N : A \wedge B$。 $\Gamma \vdash P : A \wedge B$の場合は同様に$\Gamma \vdash P\,[A]\,(\lambda a{:}A.\lambda b{:}B.a) : A$、$B$となります。
2. $\Gamma \vdash M : A$の場合は同様に$\Gamma \vdash \Lambda X.\lambda f{:}A \to X.\lambda g{:}B \to X.f\,M : A \vee B$、$B$となります。 $\Gamma \vdash P : A \vee B$、$\Gamma, x : A \vdash N_1 : C$、$\Gamma, y : B \vdash N_2 : C$の場合は、$\Gamma \vdash P\,[C]\,(\lambda x{:}A.N_1)\,(\lambda y{:}B.N_2) : C$。
3. $\Gamma \vdash P : \bot$の場合は$\Gamma \vdash P\,[C] : C$。
4. $\Gamma \vdash M : A[Y := B]$の場合は$\Gamma \vdash \Lambda X.\lambda k{:}(\forall Y.A \to X).k\,[B]\,M : \exists Y.A$。 $\Gamma \vdash P : \exists Y.A$ および $Y$ を含む $\Gamma, y : A \vdash N : C$ が $\Gamma$ または $C$ で空いていない場合は、$\Gamma \vdash P\,[C]\,(\Lambda Y.\lambda y{:}A.N) : C$。

第 3 章の迂回は $\beta$ と $\beta\forall$ 減少します。 $\exists$ の場合、導入部の削除は $N[Y := B][y := M]$ になります。
:::

::: proof
$\Gamma$、$A$、$B$、$C$、$M$、および $N$ で解放されていないバインドされた $X$ を選択します。パート 1 では、$\Gamma, k : A \to B \to X$ コンテキスト内の $k\,M\,N : X$。次に、${\to}\mathrm{I}$ と ${\forall}\mathrm{I}$ は、$X \notin \operatorname{FTV}(\Gamma)$ なので、$A \wedge B$ になります。インスタンス $P\,[A]$ のタイプは $(A \to B \to A) \to A$ です。パート 2 は、$A \to X$ と $B \to X$、およびタイプ $(A \to C) \to (B \to C) \to C$ のインスタンス $P\,[C]$ と同じです。その3は${\forall}\mathrm{E}$の1台です。パート 4 では、$k\,[B] : A[Y := B] \to X$ なので、$k\,[B]\,M : X$ になります。消去法では、$\Gamma \vdash \lambda y{:}A.N : A \to C$ および ${\forall}\mathrm{I}$ が適用されます。これは、$\Gamma$ では $Y$ が空いていないため、$\Lambda Y.\lambda y{:}A.N : \forall Y.A \to C$ が得られます。これは、$C$ では $Y$ が空いていないためです。インスタンス $P\,[C]$ のタイプは $(\forall Y.A \to C) \to C$ です。

$\wedge$ および $\vee$ の削減については、@sec:sysf-encodings を参照してください。 $\exists$ の場合、$(\Lambda X.\lambda k.k\,[B]\,M)\,[C]\,(\Lambda Y.\lambda y{:}A.N)$ という用語は、$\beta\forall$ ステップと $\beta$ ステップを経て $(\Lambda Y.\lambda y{:}A.N)\,[B]\,M$ になり、次に $\beta\forall$ ステップと $\beta$ ステップを経て $N[Y := B][y := M]$ になります。
:::

::: lean prop:sysf-connectives
:::

定義では、ルールとその迂回削減が示されていますが、製品タイプが持つ可能性のあるすべての方程式が示されているわけではありません。タイプ $A \wedge B$ の変数 $p$ の場合、$\mathrm{fst}\,p$ と $\mathrm{snd}\,p$ のペアは正規形 $\Lambda X.\lambda k.k\,(p\,[A]\,(\lambda a.\lambda b.a))\,(p\,[B]\,(\lambda a.\lambda b.b))$ を持ち、$k$、$a$、および $b$ のタイプは省略されます。これは $p$ ではないため、@thm:sysf-church-rosser によって、$\beta$ と $p$ は一致しません。

式 $\bot = \forall X.X$ は、すべての命題が成り立つことを示しています。その閉じた正規項は、$\vdash N : X$ および $N$ が閉じて正規である $\Lambda X.N$ となるため、$N$ は $\lambda$ または $\Lambda$ となり、どちらもタイプ $X$ を持ちません。したがって、$\bot$ には終了した通常期間がありません。第 6 章ですべての項が正規形であることが示されると、@prop:cuho-consistency が第 3 章の論理に対して行ったように、2 次命題論理の一貫性が得られます。

## Leanでも同じ定義

Leanでは、命題はすべての命題を定量化できます (@sec:sysf-impredicative)。したがって、Leanで定義を記述し、公理なしでLeanの接続詞と同等であることを証明できます。

```lean
def ImpAnd (A B : Prop) : Prop := ∀ C : Prop, (A → B → C) → C
def ImpFalse : Prop := ∀ C : Prop, C

theorem impAnd_iff (A B : Prop) : ImpAnd A B ↔ A ∧ B :=
  Iff.intro (fun h => h (A ∧ B) (fun a b => ⟨a, b⟩))
    (fun ⟨a, b⟩ _ k => k a b)

theorem impFalse_iff : ImpFalse ↔ False :=
  Iff.intro (fun h => h False) (fun h => h.elim)

#print axioms impAnd_iff  -- does not depend on any axioms
```

`impAnd_iff` の最初の方向は、引数としてペアを持つ $C = A \wedge B$ のインスタンスです。

::: check chk:sysf-logic
1. 上記の定義を使用して、$A \wedge B \to B \wedge A$ 型の用語を記述します。
2. $\exists Y.Y$ 型の閉じた項を与え、この公式が成り立つ理由を述べてください。
3. $\exists$ の消去において、$C$ で $Y$ が自由でなければならないのはなぜですか?
:::
