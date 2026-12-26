---
title: 「ジラールのパラドックス」
---

このセクションは F4 の約束を守っています。つまり、すべての型の型に関する型理論は矛盾しています (@prop:typ-no-type-in-type)。ハルケンに短い期間を与え、それを手作業とプログラムでチェックし、それが決して正常な形に到達しないことを示します。

## システム

純粋な型システム λ* には、1 つのソート $*$、公理 $* : *$ および規則 $(*, *)$ (@def:dept-pts) があります。これは、他のタイプを除いた 1971 年の Martin-Löf の理論です。 **ジラールのパラドックス** とは、λ* が矛盾しているという事実、またはそれを証明する用語です。 Hurkens は、$*$、$\square$、$\triangle$ の種類、$* : \square$ と $\square : \triangle$ の公理、$(*, *)$、$(\square, *)$、$(\square, \square)$、$(\triangle, \square)$ [@hurkens1995] の規則を備えた、より弱いシステム λU⁻ で動作しました。 λU⁻ のノーソートはそれ自体が用語です。ルール $(\triangle, \square)$ は、構文計算に欠けているものです。それは、あらゆる種類を定量化する種類を形成します。

$\bot = \Pi q{:}*.\,q$ と $\neg A = A \to \bot$ を書き込み、種類 $X$ の場合は $X \to *$、$X$ の述語に対して $\mathcal{P}X$ を書き込みます。ハルケンスの用語は定義に基づいて構築されています
$$ U = \Pi X{:}\square.\,((\mathcal{P}\mathcal{P}X \to X) \to \mathcal{P}\mathcal{P}X), \qquad \sigma = \lambda s{:}U.\,s\,U\,\tau, $$
$$ \tau = \lambda t{:}\mathcal{P}\mathcal{P}U.\,\lambda X{:}\square.\,\lambda f{:}\mathcal{P}\mathcal{P}X \to X.\,\lambda p{:}\mathcal{P}X.\,t\,(\lambda x{:}U.\,p\,(f\,(x\,X\,f))), $$
$$ \Delta = \lambda y{:}U.\,\neg\,\Pi p{:}\mathcal{P}U.\,(\sigma\,y\,p \to p\,(\tau\,(\sigma\,y))), \qquad \Omega = \tau\,(\lambda p{:}\mathcal{P}U.\,\Pi x{:}U.\,(\sigma\,x\,p \to p\,x)). $$ {#eq:univ-hurkens-defs}
ここでは、$(\triangle, \square)$ ルールによる $U : \square$ ですが、$\tau : \mathcal{P}\mathcal{P}U \to U$、$\sigma : U \to \mathcal{P}\mathcal{P}U$、$\Delta : \mathcal{P}U$、および $\Omega : U$ です。 λ* では、同じ用語で $\square$ の代わりに $*$ を入力します。

## 規約を読む

$U$ の要素をポイントとして読み取り、述語 $p : \mathcal{P}U$ をポイントのクラスとして読み取り、$\sigma\,x$ をクラスのクラスとして読み取ります。 $y$ が $\sigma\,x$ のすべてのクラスにある場合、$y$ は $x$ の前身であるとします。また、$\sigma\,x\,p$ がすべての $x$ について $p\,x$ を意味する場合、クラス $p$ は帰納的であるとします。点 $\Omega$ は帰納クラスのクラスの $\tau$ であり、$\Delta$ は $\tau\,(\sigma\,y)$ が先行していない点 $y$ を保持します。

マップ $\sigma$ は、$\tau$ をセクションとして、$U$ を $\mathcal{P}\mathcal{P}U$ にほぼ引き込んだものです。 1 つの β ステップで $\sigma\,(\tau\,t) \to \tau\,t\,U\,\tau$ が得られ、さらに 3 つで $\lambda p{:}\mathcal{P}U.\,t\,(\lambda x{:}U.\,p\,(\tau\,(x\,U\,\tau)))$ が得られ、$x\,U\,\tau$ は $\sigma\,x$ の還元です。したがって、$t : \mathcal{P}\mathcal{P}U$ と $p : \mathcal{P}U$ の場合、
$$ \sigma\,(\tau\,t)\,p =_\beta t\,(\lambda y{:}U.\,p\,(\tau\,(\sigma\,y))). $$ {#eq:univ-sigma-tau}

したがって、$\tau \circ \sigma$ の下のプリイメージが $t$ にある場合、クラスは $\sigma\,(\tau\,t)$ にあります。セットでは、$U$ はそのようなマップを持ちません。 λU⁻ では、タイプ $\mathcal{P}\mathcal{P}U$ は述語のタイプであり、サブセットのセットではなく、マップが存在します。

## パラドックス

::: theorem thm:univ-hurkens (Hurkens) {lean="none: this library has only a form of the argument in Lean itself, not the statement on the system λU⁻"}
λU⁻ では、@eq:univ-hurkens-defs の定義を使用して、用語
$$ \ell_1 = \lambda p{:}\mathcal{P}U.\,\lambda h_1{:}\Pi x{:}U.\,(\sigma\,x\,p \to p\,x).\,h_1\,\Omega\,(\lambda x{:}U.\,h_1\,(\tau\,(\sigma\,x))) $$
$$ \ell_2 = \lambda h_0.\,h_0\,\Delta\,(\lambda x{:}U.\,\lambda h_2{:}\sigma\,x\,\Delta.\,\lambda h_3.\,h_3\,\Delta\,h_2\,(\lambda p{:}\mathcal{P}U.\,h_3\,p')) \, (\lambda p{:}\mathcal{P}U.\,h_0\,p'), $$
$p' = \lambda y{:}U.\,p\,(\tau\,(\sigma\,y))$ と、証明で与えられた $h_0$ および $h_3$ のドメインには、次のタイプがあります。
$$ \ell_1 : \Pi p{:}\mathcal{P}U.\,(\Pi x{:}U.\,\sigma\,x\,p \to p\,x) \to p\,\Omega, \qquad \ell_2 : \neg\,\Pi p{:}\mathcal{P}U.\,(\Pi x{:}U.\,\sigma\,x\,p \to p\,x) \to p\,\Omega. $$
So $\ell_2\,\ell_1 : \bot$ is a closed term of λU⁻.
:::

::: proof
最初のタイプは、$\Omega$ が各帰納クラスにあることを示します。 $p$ をクラス、$h_1$ を帰納的証明とします。 Then $h_1\,\Omega$ needs a proof of $\sigma\,\Omega\,p$. @eq:univ-sigma-tau により、$\sigma\,\Omega\,p$ は $\Pi x{:}U.\,\sigma\,x\,p' \to p'\,x$ と β に等しくなります。これは、$p'$ が帰納的であることを示します。したがって、$x : U$ と $\sigma\,x\,p'$ の証明 $h$ を取り、$p'\,x$、つまり $p\,(\tau\,(\sigma\,x))$ を証明する必要があります。 $h_1\,(\tau\,(\sigma\,x))$ という用語は、$\sigma\,(\tau\,(\sigma\,x))\,p$ の証明から証明されています。$\sigma\,(\tau\,(\sigma\,x))\,p$ は、@eq:univ-sigma-tau と $t = \sigma\,x$ による $\sigma\,x\,p'$ のβに等しいです。したがって、$h_1\,(\tau\,(\sigma\,x))$ 自体は変換により $\sigma\,x\,p' \to p'\,x$ 型となり、$\ell_1$ が型付けされます。

$\ell_2$ の場合、$h_0$ を $\Omega$ が各帰納クラスにあることの証明とします。 First, $\Delta$ is inductive. Let $x : U$ and $h_2 : \sigma\,x\,\Delta$, and let $h_3 : \Pi p{:}\mathcal{P}U.\,\sigma\,x\,p \to p\,(\tau\,(\sigma\,x))$; we derive $\bot$, which proves $\Delta\,x$. $h_3\,\Delta\,h_2$ という用語は $\Delta\,(\tau\,(\sigma\,x))$ (否定) を証明するため、$\sigma\,(\tau\,(\sigma\,x))\,p$ がすべての $p$ について $p\,(\tau\,(\sigma\,(\tau\,(\sigma\,x))))$ を意味するという証明が必要です。 @eq:univ-sigma-tau により、仮説は $\sigma\,x\,p'$ となり、$h_3\,p'$ はそれを $p'\,(\tau\,(\sigma\,x))$ に送信します。これが結論です。 So $h_0\,\Delta\,(\dots)$ proves $\Delta\,\Omega$, that is $\neg\,\Pi p.\,\sigma\,\Omega\,p \to p\,(\tau\,(\sigma\,\Omega))$.最後に、各 $p$ について、$\sigma\,\Omega\,p$ の証明は、$p'$ が @eq:univ-sigma-tau によって帰納的であることを示し、$h_0\,p'$ がそれを $p'\,\Omega = p\,(\tau\,(\sigma\,\Omega))$ に変換します。これは、$\Delta\,\Omega$ が反論し、$\ell_2$ がタイプする議論です。各ステップでは λU⁻ のルールと β による変換のみを使用します。
:::

上記の解釈では、$\Omega$ は各帰納クラスにあるため十分に根拠があり、$\ell_2$ の証明は、$\tau\,(\sigma\,\Omega)$ が $\Omega$ の前身であることを示していますが、$\Delta\,\Omega$ はそうではないと言っています。これは、ブラリ・フォルティ (@thm:wo-burali-forti) のパラドックスに見られるように、十分に根拠があり、それ自体より小さいすべての十分に根拠のある注文の順序です。 @fig:univ-hurkens は用語の連鎖を描画します。

::: figure fig:univ-hurkens {fig=f7-univ-hurkens width=1.0}
用語の連鎖としてのハルケンのパラドックスのステップ。左から: ユニバース $U$、マップ $\tau$ および $\sigma$、方程式 $\sigma\,(\tau\,t)\,p = t\,(\lambda y.\,p\,(\tau\,(\sigma\,y)))$、点 $\Omega$、クラス $\Delta$。下の 2 つのボックスは、$\ell_1$、「$\Omega$ はすべての帰納的クラスに存在する」、および $\ell_2$、「これは偽である」を示します。どちらも、破線の矢印で描かれた方程式を使用します。チェーンは $\ell_2\,\ell_1 : \bot$ で終了します。
:::

::: theorem thm:univ-girard (Girard) {lean="none: the closed term of the paradox in a pure type system and the proof of its type are long"}
純粋な型システムに、公理 $s : s$ とルール $(s, s)$ を備えたソート $s$ があるとします。次に、タイプ $\Pi q{:}s.\,q$ には閉じた用語があるため、あらゆるコンテキストで各タイプ $A : s$ には用語があります。 λ* では、この項には正規形がありません。
:::

::: proof
$*$、$\square$、$\triangle$をそれぞれ$s$に送信します。このマップは、 λU⁻ の公理と規則を公理 $s : s$ と規則 $(s, s)$ に送信します。 @def:dept-pts の各ルールは同じルールに進むため、λU⁻ での導出は、新しいシステムでのステップごとの導出になります。したがって、$\ell_2\,\ell_1$ のイメージのタイプは $\Pi q{:}s.\,q$ であり、$A$ に適用すると、$A$ の項が得られます。

この項が λ* に正規形 $n$ を持っていたとします。主題の削減 (@thm:dept-subject-reduction)、$\vdash n : \Pi q{:}*.\,q$ による。通常のアプリケーションには、先頭に変数、ソート、または Π 型があります。型付き用語では、その型はソートであり、チャーチとロッサーの定理により β 型と Π 型に等しくないため、ヘッドはソートでも Π 型でもありません。したがって、閉じた型付き正規項は、ソート、Π型、または抽象化です。ソートとΠ型はタイプとしてソートを持ち、$\Pi q{:}*.\,q$ はソートではない通常の用語です。チャーチとロッサーの定理 (@thm:ulc-church-rosser) によれば、個別の正規項は β に等しくないので、$n = \lambda q{:}B.\,m$ になります。生成と Π 単射 (@lem:dept-pts-basic) により、$m$ が正規の $q : * \vdash m : q$ になります。繰り返しになりますが、$m$ は、型がソートまたは Π 型であるソート、Π 型、または抽象化ではありません。したがって、上記の注釈により、$m$ は引数を持つ変数であり、唯一の変数は $q$ であり、その型 $*$ は Π 型ではありません。したがって、$m = q$、およびそのタイプ $*$ は、$q$ と β 同等ではありません。これは矛盾です。
:::

## パラドックスを実行する

第 7 章のチェッカー `examples/F7/dept` は、システムの種類、公理、規則をデータ (@alg:dept-pts) として受け取ります。 1 つのソート `*` と公理 `* : *` の場合は λ* で、3 つのソートの場合は λU⁻ です。 `univ` は、@eq:univ-hurkens-defs の定義を書き出し、結果を入力し、ステップを制限して通常の順序でそれを削減します。

::: algorithm alg:univ-hurkens (Hurkens's term with Type : Type) {lean="none: the algorithm runs the reduction of the term of Hurkens, which is not written as a term in Lean"}
入力: ステップの制限 $N$ とトレースのステップ $K$。出力: 項のタイプ、$K$ ステップごとの項のサイズ、実行の終了方法。

1. 定義を 1 つの閉じた用語 $P$ に拡張します。
2. λ* と λU⁻ の @alg:dept-pts を使って $P$ の型を推測し、構文計算で試してみます。
3. $P$ の左端の外側の β-redex を最大 $N$ 回収縮します。 $K$ ステップごとに、$P$ のノード数を出力します。
4. 通常のフォーム、または $N$ ステップの後に停止します。
:::

ステップ 3 と 4 は `Hurkens` のループで、`Step` が 1 つの Redex を契約します。

```go file=examples/F7/univ/hurkens.go region=univ-hurkens
for n := 1; n <= limit; n++ {
    u, ok := Step(t)
    if !ok {
        return append(out, fmt.Sprintf("normal form after %d steps", n-1))
    }
    t = u
    if n%report == 0 {
        out = append(out, fmt.Sprintf("step %d: size %d", n, Size(t)))
    }
}
return append(out, fmt.Sprintf("no normal form within %d steps", limit))
```

`univ -hurkens 20000 -every 1000` が始まります

```text
λ*: paradox : Π(q : *). q (size 2553)
λU⁻: paradox : Π(q : Type0). q
λC: Π(X : *). (((X → *) → *) → X) → (X → *) → * does not fit *
step 1000: size 19175
step 2000: size 26083
```

`step 20000: size 79239` と `no normal form within 20000 steps` で終わります。 λU⁻ では、プログラムは $*$、$\square$、$\triangle$ に対して `Type0`、`Type1`、`Type2` を書き込みます。構文計算では、$\sigma$ が $s : U$ を $U$ 自体に適用する項は拒否されます。そこでは、$X$ の範囲は $*$ の型にわたっており、$U$ は一種です。 @fig:univ-loop は実行をプロットします。 @thm:univ-girard までに制限はありません。

::: figure fig:univ-loop {fig=f7-univ-loop width=1.0}
ヒュルケンスのタームで`* : *`でチェッカーを実行。軸は 1000 ステップごとの β ステップと項のノード数を示します。サイズは 2553 から始まり、途中で小さな低下がありながら、制限で 79239 に達します。右下のボックスは、項が λ* と λU⁻ に入力され、構文の計算に失敗したことを記録しています。
:::

## Lean 内のフォーム

Leanにはすべてのタイプがあるわけではありませんが、タルスキーのような宇宙 (@sec:univ-hierarchy) がその役割を果たすことができます。タイプ `V : Type` が、`Type` の各タイプのコードを保持し、一方の側で互いに元に戻す `El` とマップ `enc` および `dec` をデコードするとします。次に、@thm:univ-hurkens の証明は `A` の代わりに `El (code A)` を使用して実行され、命題が証明されます。

```lean
def HurkensStatement : Prop :=
  ∀ (V : Type) (El : V → Type) (code : Type → V)
    (enc : ∀ A, A → El (code A)) (dec : ∀ A, El (code A) → A),
    (∀ A a, dec A (enc A a) = a) → False
```

Lean 証明は `UT := ∀ X : V, (P (P (El X)) → El X) → P (P (El X))` を `P X := X → Prop` で受け取り、`U := El (code UT)` を設定します。方程式 @eq:univ-sigma-tau は `h` で書き換えられ、残りは上記の証明に従います。 Lean 4.36.0 はこれを受け入れ、`#print axioms` は公理に依存しないと報告しています。したがって、`Type` のタイプは、`Type` のすべてのタイプのコードを保持できません。

::: check chk:univ-girard-paradox
1. λ* の $\Pi q{:}*.\,q$ の型は何ですか?このタイプのクローズドタームが各タイプ $A : *$ のタームを与えるのはなぜですか?
2. 構文の微積分には λU⁻ のどの規則が欠けていますか?また、どの種類の Hurkens 項にそれが必要ですか?
:::
