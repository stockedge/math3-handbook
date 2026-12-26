---
title: 演習
---

::: exercise exr:dept-replicate {level=1}
関数 $\mathrm{replicate}$ は、$n$ と $a : \mathrm{Nat}$ を受け取り、すべてのエントリが $a$ である長さ $n$ のベクトルを返します。その Π 型を書き込み、$\Pi\mathrm{E}$ を 2 回使用して $\mathrm{replicate}\,(\mathrm{succ}\,\mathrm{zero})\,\mathrm{zero}$ の型を見つけます。
:::

::: exercise exr:dept-arrow {level=1}
次の Π タイプのうち矢印はどれですか?各矢印を $A \to B$ と書きます。

1. $\Pi n{:}\mathrm{Nat}.\,\mathrm{Vec}\,n$。
2. $\Pi n{:}\mathrm{Nat}.\,\mathrm{Nat}$。
3. $\Pi v{:}\mathrm{Vec}\,\mathrm{zero}.\,\mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero})$。
4. $\Pi A{:}\mathrm{Type}.\,A \to A$。
:::

::: exercise exr:dept-pair-projections {level=1}
$p = (\mathrm{succ}\,\mathrm{zero}, \mathrm{cons}\,\mathrm{zero}\,\mathrm{zero}\,\mathrm{nil}) : \Sigma n{:}\mathrm{Nat}.\,\mathrm{Vec}\,n$ にしましょう。 $\mathrm{fst}\,p$ と $\mathrm{snd}\,p$ の型を見つけて、2 番目が $\mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero})$ と変換可能であることを示します。
:::

::: exercise exr:dept-corner {level=1}
$A : *$ というコンテキストで、各用語の種類と、それが存在する最小のコーナーを指定します。

1. $\lambda F{:}* \to *.\,\lambda X{:}*.\,F\,(F\,X)$。
2. $\lambda P{:}A \to *.\,\lambda x{:}A.\,P\,x \to P\,x$。
3. $\lambda X{:}*.\,\lambda Y{:}*.\,\Pi Z{:}*.\,(X \to Y \to Z) \to Z$。
:::

::: exercise exr:dept-elim-from-proj {level=2}
η ルール $p \equiv (\mathrm{fst}\,p, \mathrm{snd}\,p)$ を強和に追加します。 $c[x := \mathrm{fst}\,p, y := \mathrm{snd}\,p]$ が $\Sigma\mathrm{E}$ の型を持ち、その計算規則を満たすことを示します。なぜη則が必要なのでしょうか?
:::

::: exercise exr:dept-place {level=2}
システム F、$F\omega$ (型演算子を備えたシステム F) と論理フレームワーク LF を λ キューブに配置します。それぞれについて、その下にタイプがある用語を指定してください。
:::

::: exercise exr:dept-conversion {level=2}
@eq:dept-infer と @eq:dept-check のルールを使用して、$\mathrm{cons}\,(\mathrm{succ}\,\mathrm{zero})\,\mathrm{zero}\,(\mathrm{cons}\,\mathrm{zero}\,\mathrm{zero}\,\mathrm{nil})$ が $\mathrm{Vec}\,((\lambda m.\,\mathrm{succ}\,m : \mathrm{Nat} \to \mathrm{Nat})\,(\mathrm{succ}\,\mathrm{zero}))$ に対してチェックすることを示します。書かれているように、2 つのタイプはモードのどの変更で異なりますか?
:::

::: exercise exr:dept-exists-snd {level=2}
1. $\exists x{:}A.\,P\,x$ の 2 番目の投影は、$h$ が $\langle n, q\rangle$ である場合、$h$ の証明から構築された $A$ の項 $w$ の型 $P\,w$ を持ちます。 @prop:dept-exists を使用して、$A = \mathrm{Nat}$ にはそのような $w$ が一般に存在しないことを示します。
2. Lean では、`fun h : ∃ n : Nat, n > 2 => match h with | ⟨n, _⟩ => n` は拒否されます。メッセージは @sec:dept-sigma のどのルールを適用しますか?
3. 証明内での証人の使用が許可されていることを示します。`(∃ n : Nat, n > 2) → ∃ n : Nat, n > 1` のLean証明を与えます。
:::

::: exercise exr:dept-leibniz {level=2}
ライプニッツ等式の対称性を証明します。@eq:dept-leibniz のように $\mathrm{Eq}$ を持つ $\Pi A{:}*.\,\Pi x\,y{:}A.\,\mathrm{Eq}\,A\,x\,y \to \mathrm{Eq}\,A\,y\,x$ の項を与え、その型を確認します。
:::

::: exercise exr:dept-nbe-hand {level=2}
$y$ を無料にして、$(\lambda x\,y.\,x)\,y$ 上で @alg:dept-nbe を手動で実行します。値、リードバックによる呼び出し、および結果を入力します。バインドされた変数の名前を変更する必要があるのはなぜですか?
:::

::: exercise exr:dept-compute {level=2}
Π サンプル $\lambda n\,v.\,\mathrm{cons}\,n\,\mathrm{zero}\,v$ に対して $\Pi n{:}\mathrm{Nat}.\,\mathrm{Vec}\,n \to \mathrm{Vec}\,(\mathrm{succ}\,n)$ に対して、Σ サンプル $(\mathrm{one}, \mathrm{cons}\,\mathrm{zero}\,\mathrm{zero}\,\mathrm{nil})$ に対して $\Sigma n{:}\mathrm{Nat}.\,\mathrm{Vec}\,n$ に対して、コマンド `examples/F7/dept` の `dept -check` を実行します。各モードの行数を数えます。 Σ の例のどの変換ステップで、比較前に型が変更されましたか?また、どのルールによって変更されましたか?
:::

::: exercise exr:dept-sr-sigma {level=3}
チェッカーのシステムで、主語削減 (@thm:dept-subject-reduction) を強和の射影ルールに拡張します。あなたが使用するΣの生成と単射の場合を述べてください。
:::

::: exercise exr:dept-decidable-go {level=3}
$A \equiv B$ の場合、`conv` が 2 つの型付き型 $A$ および $B$ の値に対して正確に「はい」と答えることを証明します。次に、`Normalize` が停止しない正規形の型なし項を与え、失敗した証明のステップに名前を付けます。
:::

::: exercise exr:dept-bidir-annotate {level=3}
チェッカーのシステムに $\Gamma \vdash t : A$ を入れてください。$t$ は正常ではありません。適用された各 λ と射影された各ペアにそのタイプの注釈を付け、すべての λ のドメインを削除します。結果が $A$ と照合することを証明します。
:::

::: exercise exr:dept-fomega {level=3}
@prop:dept-system-f を $F\omega$ に拡張します。その種類、タイプ、用語を $\lambda\omega$ に変換し、型指定が保持されることを証明します。
:::

::: exercise exr:dept-coquand1988 {level=4 source=coquand1988}
コカンドとフエットの後。 $\lambda C$ で作業し、@thm:dept-coc-sn を使用します。

1. $\bot = \Pi C{:}*.\,C$ 型を持つ閉じた正規項がないことを示し、$\lambda C$ が一貫していると結論付けます。
2. $\Pi X{:}*.\,X \to X$ 型の標準形式のすべての閉じた項を検索します。
:::

::: exercise exr:dept-barendregt1992 {level=4 source=barendregt1992}
バレンドレクトの後。項に対する型の依存関係を削除する、$\lambda P$ から $\lambda{\to}$ へのマップ $|\cdot|$ を定義します。ある種類の変数 $P$ は、型変数 $|P\,t| = |P|$、ファミリーの $|\lambda x{:}A.B| = |B|$、$|\Pi x{:}A.B| = |A| \to |B|$、用語では $|\lambda x{:}A.t| = \lambda x{:}|A|.\,|t|$ および $|t\,u| = |t|\,|u|$ になります。

1. $A$ と $B$ の 2 つのタイプの $A \equiv B$ が $|A| = |B|$ になることを示します。
2. $\Gamma \vdash t : A$ と $A$ 型を組み合わせると $|\Gamma| \vdash |t| : |A|$ が得られ、$|\Gamma|$ は消去された型で項変数を保持することを示します。
3. 用語のリデックス上の β ステップが 1 つの β ステップにマップされることを示し、どのステップにもマップされない β ステップを与えます。
:::

::: exercise exr:dept-lean-sigma {level=2 lean=true}
`p : (n : Nat) × Fin (n + 1)` を `⟨3, 2⟩` とします。 Lean by `rfl` で `p.fst = 3` と `p.snd = 2` を証明します。 2 番目のステートメントが適切に形成されているのはなぜですか?また、数値 `2` はどのような型を取得しますか?
:::

::: lean exr:dept-lean-sigma
:::
