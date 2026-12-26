---
title: 「Σ型」
---

ある程度の長さのベクトルは、数値 $n$ とタイプ $\mathrm{Vec}\,n$ のベクトルのペアです。製品 $A \times B$ では、2 番目のタイプが固定されているため、これを表現できません。 Σ型は依存性のある第二部を持った製品です。

::: definition def:dept-sigma (Σ型)
$\Gamma \vdash A : \mathrm{Type}$ と $\Gamma, x : A \vdash B : \mathrm{Type}$ とします。 **Σ タイプ** $\Sigma x{:}A.B$ は、$(a, b)$ と $a : A$ および $b : B[x := a]$ のペアのタイプです。そのルールは
$$ \dfrac{\Gamma \vdash A : \mathrm{Type} \quad \Gamma, x : A \vdash B : \mathrm{Type}}{\Gamma \vdash \Sigma x{:}A.B : \mathrm{Type}}\ \Sigma\mathrm{F} \qquad \dfrac{\Gamma \vdash a : A \quad \Gamma \vdash b : B[x := a]}{\Gamma \vdash (a, b) : \Sigma x{:}A.B}\ \Sigma\mathrm{I} $$
$$ \dfrac{\Gamma \vdash p : \Sigma x{:}A.B}{\Gamma \vdash \mathrm{fst}\,p : A}\ \Sigma\mathrm{E}_1 \qquad \dfrac{\Gamma \vdash p : \Sigma x{:}A.B}{\Gamma \vdash \mathrm{snd}\,p : B[x := \mathrm{fst}\,p]}\ \Sigma\mathrm{E}_2 $$
計算ルール $\mathrm{fst}\,(a, b) \to a$ および $\mathrm{snd}\,(a, b) \to b$ を使用します。依存エリミネーターがルールです
$$ \dfrac{\Gamma, z : \Sigma x{:}A.B \vdash C : \mathrm{Type} \quad \Gamma, x : A, y : B \vdash c : C[z := (x, y)] \quad \Gamma \vdash p : \Sigma x{:}A.B}{\Gamma \vdash \mathrm{rec}_{z.C}(x.y.c,\ p) : C[z := p]}\ \Sigma\mathrm{E} $$
計算ルール $\mathrm{rec}_{z.C}(x.y.c,\ (a, b)) \to c[x := a, y := b]$ を使用します。 $\mathrm{rec}_{z.C}(x.y.c,\ p)$ では、変数 $z$ は $C$ にバインドされ、$x, y$ は $c$ にバインドされます。
:::

::: lean def:dept-sigma
:::

$B$で$x$が空いていない場合、Σ型は製品$A \times B$となります。 2 番目の投影のタイプは最初の投影を使用します。 $p : \Sigma n{:}\mathrm{Nat}.\,\mathrm{Vec}\,n$、$\mathrm{snd}\,p : \mathrm{Vec}\,(\mathrm{fst}\,p)$用。 @fig:dept-sigma は、Σ 型を型のファミリーとして描画します。

::: figure fig:dept-sigma {fig=f7-dept-sigma width=1.0}
$\mathrm{Nat}$ を超えるファイバー ファミリとしての Σ タイプ $(n : \mathrm{Nat}) \times \mathrm{Fin}\,(n + 1)$。各 $n$ の上には、$n + 1$ 項の列として描かれたタイプ $\mathrm{Fin}\,(n + 1)$ が立っています。 Σ タイプの項は 1 つの列の点です。$(3, 2)$ のペアは $3$ 上の列にあり、$\mathrm{fst}$ はその基点まで下がります。
:::

エリミネーター $\Sigma\mathrm{E}$ は、ペアに依存できる型 $C$ を使用して、$(x, y)$ の値によってすべてのペアの関数を定義します。

::: proposition prop:dept-projections (エリミネーターからの投影)
$\Sigma\mathrm{F}$、$\Sigma\mathrm{I}$、$\Sigma\mathrm{E}$ を備えたシステムでは、次のように定義します。
$$ \mathrm{fst}\,p := \mathrm{rec}_{z.A}(x.y.x,\ p), \qquad \mathrm{snd}\,p := \mathrm{rec}_{z.B[x := \mathrm{fst}\,z]}(x.y.y,\ p). $$
次に、$\Sigma\mathrm{E}_1$ と $\Sigma\mathrm{E}_2$ のルールが成立し、それらの計算ルールも同様です。
:::

::: proof
$\mathrm{fst}$ の場合は、$C = A$ を入力します。 $c$ の前提は $\Gamma, x : A, y : B \vdash x : A$ であり、結論は $\mathrm{fst}\,p : A$、$\mathrm{fst}\,(a, b) = \mathrm{rec}_{z.A}(x.y.x,\ (a, b)) \to x[x := a, y := b] = a$ です。

$\mathrm{snd}$ の場合は、$C = B[x := \mathrm{fst}\,z]$ を入力します。 $c$ の前提は $y : B[x := \mathrm{fst}\,(x, y)]$ を要求し、$\mathrm{fst}\,(x, y)$ は $x$ まで計算するため、このタイプは $B$ までの計算と同等です。結論は $\mathrm{snd}\,p : B[x := \mathrm{fst}\,p]$ で、$\mathrm{snd}\,(a, b)$ は同様に $b$ まで計算されます。
:::

::: lean prop:dept-projections
:::

逆に、η ルールが必要です。$p$ は、計算 (@exr:dept-elim-from-proj) までは $(\mathrm{fst}\,p, \mathrm{snd}\,p)$ に等しいです。射影または依存エリミネータを備えた Σ 型は、強和です。

タイプとしての命題の下では、$\Sigma x{:}A.\,P\,x$ の項は、$P\,x$ を伴う $x$ が存在するという証明であり、$\mathrm{fst}$ はその証明を返します。弱和には、$z$ が空きではないタイプ $C$ のエリミネーターのみがあります。 $C := A$ を使用しても $\mathrm{fst}$ は得られますが、$\mathrm{snd}$ は得られません。

Lean には 4 つの Σ タイプがあり、その 2 つの部分の種類が異なります。

```lean
example : (n : Nat) × Vector Nat n := ⟨2, #v[0, 0]⟩
example : (n : Nat) ×' Vector Nat n := ⟨2, #v[0, 0]⟩
example : { n : Nat // n > 2 } := ⟨3, by decide⟩
example : ∃ n : Nat, n > 2 := ⟨3, by decide⟩
example (h : ∃ n : Nat, n > 2) : ∃ n : Nat, n > 1 :=
  h.elim fun n hn => ⟨n, by omega⟩
```

`Sigma` はユニバース `Type u` と `Type v` にその部分を持ち、`PSigma` はあらゆる種類の部分を持ち、`Subtype` は用語とそれに関する証明を組み合わせ、`Exists` はそれ自体が命題です。最初の 3 つは強い合計です。 `Exists` は弱い合計よりも弱いです。`Exists.elim` は命題の証明のみを与えるため、証人さえ出てきません。

::: proposition prop:dept-exists (Exists には最初の投影がありません)
Lean には、`n : Nat` ごとに `w ⟨n, trivial⟩ = n` を実行するような関数 `w : (∃ n : Nat, True) → Nat` はありません。
:::

::: proof
Leanでは、命題の任意の 2 つの証明は等しい (@prop:typ-proof-irrelevance) ため、`∃ n : Nat, True` の証明 `⟨0, trivial⟩` と `⟨1, trivial⟩` は等しいです。 `w` が存在する場合は `0 = w ⟨0, trivial⟩ = w ⟨1, trivial⟩ = 1` ですが、`Nat` では `0 ≠ 1` になります。
:::

::: lean prop:dept-exists
:::

証人を数値として返す `match` は失敗します。リカーサー `Exists.casesOn` は、`Prop` (@exr:dept-exists-snd) にのみ消去できます。

::: check chk:dept-sigma
1. $\Sigma n{:}\mathrm{Nat}.\,\mathrm{Vec}\,n$ における $(\mathrm{zero}, \mathrm{nil})$ の 2 つの投影の種類は何ですか?
2. 最初の部分のタイプとして命題を許可できるのは、`Sigma`、`PSigma`、`Subtype`、`Exists` のうちどれですか?
:::
