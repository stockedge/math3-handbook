---
title: デカルト閉圏とラムダ計算
---

2 つの数値を加算するプログラムは、2 つの自由変数を持つ項 $x + y$ です。単純に型付けされた $\lambda$ 計算はそのような項を記述し、$\lambda$ 抽象化によってそれらの項から関数を形成します。このセクションでは、自由変数を持つ各項をデカルト閉圏の射として読み取り、各抽象化を転置として読み取ります。

## 種類と用語

基本タイプ $o, o', \dots$ のセットを修正します。これらの型は 3 つのルールに従ってそれらから構築されます。$1$ は型であり、型 $A$ および $B$ の場合、積 $A \times B$ と関数型 $A \to B$ が型です。コンテキスト $\Gamma = x_1 : A_1, \dots, x_n : A_n$ には、さまざまな変数とその型がリストされます。用語とその型は、$\Gamma \vdash t : B$ が「$\Gamma$ コンテキストでは $t$ の型が $B$ である」というルールに基づいています。

1. 各 $x_i$ はタイプ $A_i$ を持ち、空のペア $\langle\rangle$ はタイプ $1$ を持ちます。
2. $s : A$ と $t : B$ の場合は、$\langle s, t \rangle : A \times B$。 $t : A \times B$の場合は、$\operatorname{fst} t : A$と$\operatorname{snd} t : B$。
3. $s : A \to B$ および $t : A$ の場合、アプリケーション $s \, t$ のタイプは $B$ になります。
4. $\Gamma, x : A \vdash t : B$の場合は$\Gamma \vdash \lambda x. t : A \to B$。

微積分には項だけでなく方程式もあります。 $\beta$ ルール $(\lambda x. t) \, s = t[s / x]$ は、$x$ を $s$ に置き換えます。また、$\eta$ ルール $\lambda x. g \, x = g$ は、$g$ で $x$ が空いていない場合に適用されます。ペアには $\operatorname{fst} \langle s, t \rangle = s$、$\operatorname{snd} \langle s, t \rangle = t$、$\langle \operatorname{fst} p, \operatorname{snd} p \rangle = p$ というルールがあり、タイプ $1$ の各項は $\langle\rangle$ と等しくなります。

## 射としての項

Let $\mathcal{C}$ be a cartesian closed category, with an object $[o]$ for each base type. $[1] = 1$、$[A \times B] = [A] \times [B]$、$[A \to B] = [B]^{[A]}$を入れます。 A context gives the product $[\Gamma] = [A_1] \times \dots \times [A_n]$, which is $1$ for the empty context. By induction on the rules, a term $\Gamma \vdash t : B$ gives a morphism $[t] \colon [\Gamma] \to [B]$:
$$ [x_i] = \pi_i , \qquad [\langle s, t \rangle] = \langle [s], [t] \rangle , \qquad [\operatorname{fst} t] = \pi_1 \circ [t] , \qquad [s \, t] = \operatorname{ev} \circ \langle [s], [t] \rangle , \qquad [\lambda x. t] = \widehat{[t]} . $$ {#eq:mcc-解釈}
Here $\langle\rangle$ goes to the morphism $[\Gamma] \to 1$, and $\operatorname{snd}$ is like $\operatorname{fst}$. In the last formula $[t]$ is a morphism $[\Gamma] \times [A] \to [B]$, and its transpose (@eq:mcc-transpose) is a morphism $[\Gamma] \to [B]^{[A]}$.

In $\mathsf{Set}$ the morphism $[t]$ is the map that computes the value of $t$ from the values of its free variables. @fig:mcc-lambda shows the term $\lambda x. f(x, y)$ in the context $y : B$.

::: figure fig:mcc-lambda {fig=f6-mcc-lambda width=0.95}
The term $\lambda x. f(x, y)$ as a morphism of a cartesian closed category, and its values in $\mathsf{Set}$. (a) In the context $y : B, x : A$, the term $f(x, y)$ is a morphism $[f(x, y)] \colon B \times A \to C$. The term $\lambda x. f(x, y)$ in the context $y : B$ is its transpose $B \to C^A$, the dashed arrow. (b) $A = \{0, 1\}$、$B = \{0, 1, 2\}$、$C = \{0, 1\}$、および $f(x, y) = x + y \bmod 2$ の場合、表には、$0$ および $1$ での値のペアとして、各 $y$ のマップ $\lambda x. f(x, y) \colon A \to C$ がリストされます。 The program checks the $\beta$ rule for all $a$ and $y$, and the $\eta$ rule for all $64$ maps $g \colon B \to C^A$.
:::

The equations of the calculus hold in each cartesian closed category. The proof uses the substitution rule $[t[s / x]] = [t] \circ \langle 1_{[\Gamma]}, [s] \rangle$, which follows by induction on $t$.

::: proposition prop:mcc-beta-eta (The $\beta$ and $\eta$ rules hold) {lean="none: Mathlib has no simply typed lambda calculus, no substitution of terms and no interpretation of terms in a cartesian closed category"}
$\Gamma, x : A \vdash t : B$、$\Gamma \vdash s : A$、$\Gamma \vdash g : A \to B$とします。次に、$[(\lambda x. t) \, s] = [t[s / x]]$、$[\lambda x. g \, x] = [g]$。
:::

::: proof
@eq:mcc-interpretation および @eq:mcc-transpose により、
$$ [(\lambda x. t) \, s] = \operatorname{ev} \circ \langle \widehat{[t]}, [s] \rangle = \operatorname{ev} \circ (\widehat{[t]} \times 1_{[A]}) \circ \langle 1_{[\Gamma]}, [s] \rangle = [t] \circ \langle 1_{[\Gamma]}, [s] \rangle , $$
そしてこれは$[t[s / x]]$です。 $\Gamma, x : A$ というコンテキストでは、$g$ という用語は $[g] \circ \pi_1$ であるため、$[g \, x] = \operatorname{ev} \circ \langle [g] \circ \pi_1, \pi_2 \rangle = \operatorname{ev} \circ ([g] \times 1_{[A]})$ になります。 @eq:mcc-transpose の一意性により、その転置は $[g]$ になります。
:::

ペアと $1$ の規則は、製品と端末オブジェクトの定義によって保持されます。したがって、ルールが等しくする項は等しい射を与えます。

## 証明、プログラム、射

タイプを命題として読み取ります。$A \times B$ は「$A$ および $B$」として、$A \to B$ は「$A$ は $B$ を暗黙的に示す」として、$1$ は「true」として読み取ります。次に、項の規則はこれらの接続詞の自然演繹規則となり、文脈 $\Gamma$ 内のタイプ $B$ の項は、仮定 $\Gamma$ からの $B$ の証明になります。この証明とプログラムの一致は、カリーとハワードによるものです。 Lambek は、証明とプログラムはデカルト閉圏の射であるという 3 番目の側面を追加しました。

Lambek の結果には [@lambek1986] という 2 つの方向があります。上記の方程式までの型と項は、基本型に対して自由デカルト閉圏を形成し、それが $\mathcal{C}$ に与える関手は解釈 $t \mapsto [t]$ です。逆に、各デカルト閉カテゴリは内部言語を持ち、その型はそのオブジェクトであり、その項はその射です。したがって、項方程式は、ルールが証明する場合には、すべてのデカルト閉圏に正確に当てはまります。

ヘイティング代数は、2 つのオブジェクト間に最大 1 つの射を含むデカルト閉圏です。そこには $[A \to B] = [A] \Rightarrow [B]$ があり、用語では $[\Gamma] \le [B]$ とだけ書かれています。証明は忘れられ、証明性だけが保持されます。

## 型理論とLean {#sec:mcc-link-f7 link=F7,F4}

このセクションは、章を F7 および F4 にリンクしており、本の残りの部分はそれに依存しません。

F7 は、@def:stlc-type の単純な型、@def:stlc-context のコンテキスト、および @def:stlc-typing の型付け判定を使用して、[[単純型付きラムダ計算|単純型付き $\lambda$ 計算]] を開発します。そのルールは、このセクションの関数タイプのルールと同じです。次に、F7 はペアを追加し、証明項 @def:cuho-proof-term を使用して [[curry-howard-correspondence|Curry-Howard communication]] (@thm:cuho-curry-howard) を記述します。解釈 @eq:mcc-interpretation はこれらの証明項を各デカルト閉圏の射に送り、@prop:mcc-beta-eta は等しい項が等しい射を与えると述べています。

Lean は、さらに多くの型形成機能を備えた型付き $\lambda$ 計算です。 F4 は [[関数タイプ|関数タイプ]] (@def:typ-function-type) を導入し、2 つの引数の関数を 2 つの方法 (@ex:typ-two-ways) で記述します: ペアの関数として、および関数を返す関数として。 Mathlib には、`Equiv.curry` としての型に対する @thm:mcc-set-ccc の全単射があります。

```lean
example (A B C : Type) : (A × B → C) ≃ (A → B → C) := Equiv.curry A B C

example (A B C : Type) : (A × B → C) ≃ (A → B → C) :=
  ⟨fun f a b => f (a, b), fun g p => g p.1 p.2, fun _ => rfl, fun _ => rfl⟩
```

2 番目の証明は、@alg:mcc-curry の 2 つのマップを書き込みます。 $\beta$ ルールと $\eta$ ルールは定義上Leanに適用されるため、`rfl` はそれらが逆であることを証明します。

::: check chk:mcc-lambda
1. 文脈 $y : B$ で、射 $[B] \times [A] \to [A] \times [B]$ の転置として射 $[\lambda x. \langle x, y \rangle] \colon [B] \to ([A] \times [B])^{[A]}$ を見つけ、それを $\mathsf{Set}$ に記述します。
2. コンテキスト $x : A, y : B$ で、$[\operatorname{fst} \langle x, y \rangle]$ を計算し、それが $[x]$ と等しいことを確認します。
3. Heyting 代数 $\{0, 1\}$ では、$[A]$ および $[B]$ の 4 つの選択肢すべてについて、タイプ $A \to (B \to A)$ の $[\lambda x. \lambda y. x]$ を計算します。
:::
