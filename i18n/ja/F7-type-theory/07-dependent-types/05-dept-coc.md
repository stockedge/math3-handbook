---
title: 「構築の微分積分」
---

立方体の上部の角には、3 つの依存形態がすべて含まれています。 Coquand と Huet は、プログラム、命題、証明 [@coquand1988] のための 1 つのシステムとしてこれを導入し、Leanのロジックはそこから派生しています。

::: definition def:dept-coc (構築の微積分)
**構文計算** $\lambda C$ は、$*$ および $\square$ の種類、公理 $* : \square$、および 4 つの規則 $(*, *)$、$(\square, *)$、$(*, \square)$、および $(\square, \square)$ を含む純粋な型システムです。
:::

::: lean def:dept-coc
:::

$\lambda C$ では、ソート $*$ が `Prop` の役割を果たし、$\mathrm{Nat}$ などのデータ型も $*$ に存在します。ルール $(\square, *)$ は、$*$ を述語的 (@sec:sysf-impredicative) にします。 $\Pi P{:}*.\,P \to P$ は、それ自体を含むすべての命題を定量化し、再び命題になります。Leanの `Prop` は、@fig:dept-pts のルール $(s, \mathrm{Prop}, \mathrm{Prop})$ によって述語的であり、そのユニバース `Type u` は述語的です。 `LeanSorts` と `examples/F7/dept` の種類には違いが示されています。

```text
Π(P : Prop). P → P : Prop
Π(A : Type0). A → A : Type1
Π(A : Type0). Prop : Type1
```

システム F は $\lambda C$ (@prop:dept-system-f) 内に存在し、高次ロジックも同様です。 $A$ 上の述語は、$(*, \square)$ による用語 $P : A \to *$ であり、述語上の述語の種類は $(A \to *) \to *$ ($(\square, \square)$ による) であり、述語上の量化子は $(\square, *)$ を使用します。接続詞はシステム F (@sec:sysf-logic) のエンコーディングを持ちます。
$$ \begin{gathered} \bot := \Pi C{:}*.\,C, \qquad A \wedge B := \Pi C{:}*.\,(A \to B \to C) \to C, \\ \exists x{:}A.\,P\,x := \Pi C{:}*.\,(\Pi x{:}A.\,P\,x \to C) \to C. \end{gathered} $$ {#eq:dept-hol}

ライプニッツは、一方のすべての特性が他方の特性である場合、2 つのものが等しいと呼びました。 $\lambda C$ では次のように定義されています。
$$ \mathrm{Eq} := \lambda A{:}*.\,\lambda x{:}A.\,\lambda y{:}A.\,\Pi P{:}A \to *.\,P\,x \to P\,y, \qquad \mathrm{refl} := \lambda A{:}*.\,\lambda x{:}A.\,\lambda P{:}A \to *.\,\lambda h{:}P\,x.\,h. $$ {#eq:dept-leibniz}
チェッカーは両方の角を入力します。

```text
λ(A : *). λ(x : A). λ(y : A). Π(P : A → *). P x → P y
  : Π(A : *). A → A → *
  in λC
λ(A : *). λ(x : A). λ(P : A → *). λ(h : P x). h
  : Π(A : *). Π(x : A). Π(P : A → *). P x → P x
  in λP2, λC
```

等価性には 4 つのルールすべてが必要です。$A \to *$ は $(*, \square)$ を使用し、$P$ に対する量化子は $(\square, *)$ を使用し、種類 $\Pi A{:}*.\,A \to A \to *$ は $(\square, \square)$ を使用します。反射性は証明なので、$(\square, \square)$は必要ありません。Leanでは、$*$ の `Prop` を使用します。

```lean
namespace Dept
def Leibniz {A : Type} (x y : A) : Prop := ∀ P : A → Prop, P x → P y
theorem Leibniz.refl {A : Type} (x : A) : Leibniz x x := fun _ h => h
theorem Leibniz.trans {A : Type} {x y z : A} (h : Leibniz x y) (k : Leibniz y z) :
    Leibniz x z :=
  fun P px => k P (h P px)
end Dept
```

対称には、目的に合わせて選択されたプロパティ (@exr:dept-leibniz) が必要です。

::: theorem thm:dept-coc-sn (Strong normalization of the calculus of constructions) {lean="none: the proof of strong normalization for the calculus of constructions is long"}
$\lambda C$ に型があるすべての用語は強力に正規化されています。
:::

証明なしで定理を述べます。 Coquand と Huet の証明は、第 6 章 (@thm:girsn-girard) [@coquand1988] の還元候補を拡張します。 @thm:dept-cube のパート 1 までに、定理は 8 つのコーナーすべてをカバーしています。 $\bot$ (@exr:dept-coquand1988) 型を持つ閉じた正規項がないため、$\lambda C$ の一貫性が保たれ、変換が決定可能になります (@sec:dept-checking)。

::: check chk:dept-coc
1. $\Pi P{:}*.\,P$ は $*$ のような用語ですか、それとも $\lambda C$ の $\square$ のような用語ですか?
2. $A \vee B$ を @eq:dept-hol の形式で書きます。
3. $\mathrm{Eq}\,A$の種類には$\lambda C$のどのルールが使用されますか?
:::
