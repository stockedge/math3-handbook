---
title: 「ルール」
---

微積分の判定は左側に 2 つの部分があります。コンテキスト $\Gamma$ は、第 7 章と同様に、ローカル変数を保持します。グローバル環境は、定数とその型、および定義の場合はその値を保持します。

::: definition def:cic-environment (Global environment) {lean="none: this library has only environments for a fragment with Nat built in, not inductive declarations"}
**グローバル環境** $\mathcal{E}$ は、宣言の有限リストであり、それぞれが次の 3 種類のいずれかです。

1. 公理$c : A$。
2. 定義 $c : A := t$;
3. @def:indt-declaration のように、以前の $T$ とそのコンストラクターを含む型の帰納的宣言。これにより、各コンストラクター $c$ の定数 $T$、$T.c$、およびリカーサー $T.\mathrm{rec}$ が追加されます。

名前は最大 1 回宣言され、各宣言ではその前に宣言された定数のみが使用されます。各宣言で $A$ が型であり、その前の環境に $t : A$ があり、各帰納的宣言がそこで @def:cic-inductive を満たす場合、環境は適切に形成されています。
:::

環境の定数には閉じた型があるため、定数は各コンテキストで使用できます。定義 $c : A := t$ はδステップ $c \to_\delta t$ を与えます。

::: definition def:cic-judgement (The rules) {lean="none: this library has only a fragment with simple types, not the sorts and the dependent types of the book"}
種類は、$u = 0, 1, 2, \dots$ に対する $\mathrm{Sort}\,u$、$\mathrm{Prop} = \mathrm{Sort}\,0$ および $\mathrm{Type}\,u = \mathrm{Sort}\,(u+1)$ です。 $\mathrm{imax}(u, 0) = 0$ と $\mathrm{imax}(u, v) = \max(u, v)$ を $v > 0$ にします。この用語は、@def:dept-pts の用語に定数を追加したものです。
$$ t ::= x \mid c \mid \mathrm{Sort}\,u \mid \Pi x{:}t.t \mid \lambda x{:}t.t \mid t\,t. $$
ルールにより$\mathcal{E}; \Gamma \vdash t : A$という判定が下されます
$$ \dfrac{}{\mathcal{E}; \Gamma \vdash \mathrm{Sort}\,u : \mathrm{Sort}\,(u+1)}\ \mathrm{sort} \qquad \dfrac{x : A \in \Gamma}{\mathcal{E}; \Gamma \vdash x : A}\ \mathrm{var} \qquad \dfrac{(c : A) \in \mathcal{E}}{\mathcal{E}; \Gamma \vdash c : A}\ \mathrm{const} $$
$$ \begin{gathered} \dfrac{\mathcal{E}; \Gamma \vdash A : \mathrm{Sort}\,u \quad \mathcal{E}; \Gamma, x : A \vdash B : \mathrm{Sort}\,v}{\mathcal{E}; \Gamma \vdash \Pi x{:}A.B : \mathrm{Sort}\,(\mathrm{imax}(u, v))}\ \Pi \\[8pt] \dfrac{\mathcal{E}; \Gamma, x : A \vdash b : B \quad \mathcal{E}; \Gamma \vdash \Pi x{:}A.B : \mathrm{Sort}\,u}{\mathcal{E}; \Gamma \vdash \lambda x{:}A.b : \Pi x{:}A.B}\ \lambda \end{gathered} $$
$$ \dfrac{\mathcal{E}; \Gamma \vdash f : \Pi x{:}A.B \quad \mathcal{E}; \Gamma \vdash a : A}{\mathcal{E}; \Gamma \vdash f\,a : B[x := a]}\ \mathrm{app} \qquad \dfrac{\mathcal{E}; \Gamma \vdash t : A \quad \mathcal{E}; \Gamma \vdash B : \mathrm{Sort}\,u \quad A \equiv B}{\mathcal{E}; \Gamma \vdash t : B}\ \mathrm{conv} $$
ここで、$\mathcal{E}$ は整形式、$\Gamma$ は $\mathcal{E}$ の整形式コンテキスト、$(c : A) \in \mathcal{E}$ は、$\mathcal{E}$ が $A$ 型の $c$ を宣言することを意味します。変換 $\equiv$ は、以下を含む項の最小の合同です。

1. β ステップ $(\lambda x{:}A.b)\,a \to_\beta b[x := a]$。
2. $\mathcal{E}$ の各定義 $c : A := t$ のδステップ $c \to_\delta t$。
3. @def:indt-recursor のような、$\mathcal{E}$ のリカーサーの ι ステップ。
4. η方程式 $\lambda x{:}A.f\,x \equiv f$。ここで、$x$ は $f$ では自由ではありません。
:::

ソート、Π、λ、およびアプリケーションのルールは、ソート $\mathrm{Sort}\,u$、公理 $\mathrm{Sort}\,u : \mathrm{Sort}\,(u+1)$、およびルール $(u, v, \mathrm{imax}(u, v))$ を持つ純粋な型システムのルールです。 Π の規則には 2 つのケースがあります。 $B$ が命題である場合、$A$ の種類が何であれ、$v = 0$ と $\Pi x{:}A.B$ は命題です。これは `Prop` の予測不能性であり、構文計算のルール $(\square, *)$ です。それ以外の場合、レベルは最大であり、`Prop` より上の階層は述語的です。$\Pi x{:}\mathrm{Type}.\,x$ のタイプは、$\mathrm{Type}$ ではなく、$\mathrm{Type}\,1$ です。公理$\mathrm{Sort}\,u : \mathrm{Sort}\,u$はジラールのパラドックスを与えることになるが、それは第10章で構築される。

各 ι ステップは、コンストラクター上のリカーサーの計算です。 `Nat` のリカーサーの場合、動機が $M$、ケースが $z$ および $s$ の場合、2 つのステップは次のとおりです。
$$ \mathrm{Nat.rec}\,M\,z\,s\,\mathrm{Nat.zero} \to_\iota z, \qquad \mathrm{Nat.rec}\,M\,z\,s\,(\mathrm{Nat.succ}\,n) \to_\iota s\,n\,(\mathrm{Nat.rec}\,M\,z\,s\,n). $$
η 方程式はLeanの変換の一部であり、$\lambda x{:}\mathrm{Nat}.\,\mathrm{Nat.succ}\,x$ を $\mathrm{Nat.succ}$ と等しくします。これは関係 $\to$ を書き換えるステップではありません。この章では、$\to$ は $\to_\beta$、$\to_\delta$、および $\to_\iota$ の和集合であり、$\twoheadrightarrow$ はその帰納的および推移的閉包です。 @fig:cic-conversion は 4 対 1 の例を示しています。

::: figure fig:cic-conversion {fig=f7-cic-conversion width=1.0}
4 種類の変換の一例では、`Nat.add` に @eq:cic-add の定義を追加します。 η 方程式は、`Nat.succ` を λ 項に変換します。 δ ステップは `Nat.add` を展開し、2 つの β ステップは引数を配置し、リカーサーは ι ステップ、2 つの β ステップ、および ι ステップによって $1 = \mathrm{Nat.succ}\,0$ を計算します。カーネルは同じステップを出力します。
:::

この章では、$\mathrm{add}$ が定義です
$$ \mathrm{add} : \mathrm{Nat} \to \mathrm{Nat} \to \mathrm{Nat} := \lambda (n\,m : \mathrm{Nat}).\,\mathrm{Nat.rec}\,(\lambda \_.\,\mathrm{Nat})\,n\,(\lambda (k\,\mathit{ih} : \mathrm{Nat}).\,\mathrm{Nat.succ}\,\mathit{ih})\,m, $$ {#eq:cic-add}
これは、Lean の `Nat.add` と同様に、2 番目の引数で帰納的に行われます。 δ ステップ 1 つ、β ステップ 2 つ、ι ステップ 1 つで $\mathrm{add}\,n\,0 \twoheadrightarrow n$、したがって $\mathrm{Eq}\,\mathrm{Nat}\,(\mathrm{add}\,n\,0)\,n \equiv \mathrm{Eq}\,\mathrm{Nat}\,n\,n$ になります。 $\mathrm{add}\,0\,n$ という用語がスタックしています。その再帰関数は、$n$ がコンストラクターになるのを待ちます。

::: check chk:cic-rules
1. $\Pi A{:}\mathrm{Prop}.\,A$ にはどの種類があり、$\Pi A{:}\mathrm{Type}.\,A$ にはどの種類がありますか?
2. $\mathrm{add}\,2\,0$ を $2$ に変える手順を書きます。
:::
